#!/usr/bin/env node
import { execFile as execFileCallback } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { basename, dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { promisify } from "node:util";

const execFile = promisify(execFileCallback);
const STABLE = /^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$/;
const RC = /^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-rc\.([1-9][0-9]*)$/;
const SHA = /^[a-f0-9]{40}$/;
const DIGEST = /^sha256:[a-f0-9]{64}$/;
const CHART_PATHS = [
  "charts/inari-server",
  "charts/inari-console",
  "charts/inari-platform",
  "charts/inari-platform-graphs",
];
const REPOSITORIES = {
  server: "https://github.com/7K-Inari/inari-server.git",
  agent: "https://github.com/7K-Inari/inari-agent.git",
  console: "https://github.com/7K-Inari/inari-ui.git",
};

export function validateVersion(version, channel) {
  const valid = channel === "rc" ? RC.test(version) : channel === "stable" ? STABLE.test(version) : false;
  if (!valid) {
    const expected = channel === "rc" ? "X.Y.Z-rc.N" : channel === "stable" ? "X.Y.Z" : "channel rc or stable";
    throw new Error(`invalid ${channel} version '${version}' (expected ${expected})`);
  }
  return true;
}

function sorted(value) {
  if (Array.isArray(value)) return value.map(sorted);
  if (value && typeof value === "object") {
    return Object.fromEntries(Object.keys(value).sort().map((key) => [key, sorted(value[key])]));
  }
  return value;
}

export function canonicalJson(value) {
  return JSON.stringify(sorted(value));
}

function sha256(value) {
  return `sha256:${createHash("sha256").update(value).digest("hex")}`;
}

async function removeTempTree(path) {
  await rm(path, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
}

function scalar(text, key, path) {
  const match = text.match(new RegExp(`^${key}:\\s*["']?([^\\s"'#]+)`, "m"));
  if (!match) throw new Error(`${path}: missing ${key}`);
  return match[1];
}

function sectionScalar(text, section, key, path) {
  const lines = text.split("\n");
  const start = lines.findIndex((line) => line.trimEnd() === `${section}:`);
  if (start < 0) throw new Error(`${path}: missing ${section} section`);
  for (let index = start + 1; index < lines.length; index += 1) {
    const line = lines[index];
    if (line && !/^\s/.test(line)) break;
    const escapedKey = key.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    const match = line.match(new RegExp(`^\\s+${escapedKey}:\\s*["']?([^\\s"'#]+)`));
    if (match) return match[1];
  }
  throw new Error(`${path}: missing ${section}.${key}`);
}

function optionalSectionScalar(text, section, key, path) {
  try {
    return sectionScalar(text, section, key, path);
  } catch (error) {
    if (error.message.includes(": missing")) return null;
    throw error;
  }
}

async function readBundle(io, ref, channel) {
  const charts = {};
  for (const path of CHART_PATHS) {
    const chartPath = `${path}/Chart.yaml`;
    const text = await io.readBundle(ref, chartPath);
    const name = basename(path);
    const version = scalar(text, "version", chartPath);
    try {
      validateVersion(version, channel);
    } catch (error) {
      throw new Error(`${chartPath}: invalid chart version: ${error.message}`);
    }
    const channelAnnotation = optionalSectionScalar(text, "annotations", "inari.io/release-channel", chartPath);
    const releaseChannel = channelAnnotation || (channel === "stable" ? "stable" : "<missing>");
    if (releaseChannel !== channel) {
      throw new Error(`${chartPath}: release-channel ${releaseChannel} does not match ${channel}`);
    }
    charts[name] = {
      version,
      appVersion: scalar(text, "appVersion", chartPath),
      releaseChannel,
    };
  }
  const consoleValuesPath = "charts/inari-console/values.yaml";
  const consoleValues = await io.readBundle(ref, consoleValuesPath);
  const platformValuesPath = "charts/inari-platform/values.yaml";
  const platformValues = await io.readBundle(ref, platformValuesPath);
  return {
    charts,
    consoleTag: sectionScalar(consoleValues, "bundle", "tag", consoleValuesPath),
    agentRecommended: sectionScalar(platformValues, "agent", "recommended", platformValuesPath).replace(/^v/, ""),
  };
}

function checkBundleSelection(bundle, selection) {
  for (const [chart, component] of [["inari-server", "server"], ["inari-console", "console"]]) {
    if (bundle.charts[chart].appVersion !== selection[component].version) {
      throw new Error(`${chart} appVersion ${bundle.charts[chart].appVersion} does not match ${component} ${selection[component].version}`);
    }
  }
  if (bundle.consoleTag !== selection.console.version) {
    throw new Error(`inari-console bundle.tag ${bundle.consoleTag} does not match console ${selection.console.version}`);
  }
  if (bundle.agentRecommended !== selection.agent.version) {
    throw new Error(`agent recommendation ${bundle.agentRecommended} does not match ${selection.agent.version}`);
  }
}

function artifactReferences(selection) {
  return {
    "server.imageDigest": `ghcr.io/7k-inari/inari-server:${selection.server.version}`,
    "server.kubeproxyDigest": `ghcr.io/7k-inari/inari-kubeproxy:${selection.server.version}`,
    "server.openApiDigest": `ghcr.io/7k-inari/inari-server-openapi:${selection.server.version}`,
    "agent.imageDigest": `ghcr.io/7k-inari/inari-agent:v${selection.agent.version}`,
    "agent.chartDigest": `ghcr.io/7k-inari/charts/inari-agent:${selection.agent.chartVersion}`,
    "console.bundleDigest": `ghcr.io/7k-inari/inari-ui-bundle:${selection.console.version}`,
    "console.serverContractOpenApiDigest": `ghcr.io/7k-inari/inari-server-openapi:${selection.console.serverContractVersion}`,
  };
}

async function stableRelease(name, repository, tag, io) {
  let release;
  try {
    release = await io.resolveStableRelease(repository, tag);
  } catch (error) {
    throw new Error(`${name} stable release ${tag} cannot be resolved: ${error.message}`);
  }
  if (release.draft !== false || release.prerelease !== false) {
    throw new Error(`${name} stable release ${tag} must be published, non-draft, and non-prerelease`);
  }
  if (!SHA.test(release.sourceSha)) throw new Error(`${name} stable release ${tag} has no full source commit`);
  if (typeof release.releaseUrl !== "string" || !release.releaseUrl) {
    throw new Error(`${name} stable release ${tag} has no release URL`);
  }
  return release;
}

async function verifyStableRelease(name, repository, component, io) {
  const release = await stableRelease(name, repository, component.sourceTag, io);
  if (release.sourceSha !== component.sourceSha) {
    throw new Error(`${name} source tag ${component.sourceTag} moved to ${release.sourceSha}, expected ${component.sourceSha}`);
  }
  return release;
}

async function verifyAgentChart(selection, io) {
  const ref = `ghcr.io/7k-inari/charts/inari-agent@${selection.agent.chartDigest}`;
  let chart;
  try {
    chart = await io.readAgentChart(ref);
  } catch (error) {
    throw new Error(`digest-pinned agent chart ${ref} cannot be read: ${error.message}`);
  }
  if (chart.version !== selection.agent.version) {
    throw new Error(`agent chart version ${chart.version} does not match ${selection.agent.version}`);
  }
  if (chart.appVersion !== `v${selection.agent.version}`) {
    throw new Error(`agent chart appVersion ${chart.appVersion} does not match v${selection.agent.version}`);
  }
}

async function resolveSelection(versions, io) {
  for (const name of ["server", "agent", "console"]) validateVersion(versions[name], "stable");
  const selection = {};
  for (const name of ["server", "agent", "console"]) {
    const version = versions[name];
    const sourceTag = `v${version}`;
    const release = await stableRelease(name, REPOSITORIES[name], sourceTag, io);
    selection[name] = { version, sourceTag, sourceSha: release.sourceSha };
  }
  const uiPackage = await io.readUiPackage(selection.console.sourceSha);
  try {
    validateVersion(uiPackage.inariServerSpecVersion, "stable");
  } catch (error) {
    throw new Error(`console server contract must be a strict stable version: ${error.message}`);
  }
  const contractRelease = await stableRelease(
    "console server contract",
    REPOSITORIES.server,
    `v${uiPackage.inariServerSpecVersion}`,
    io,
  );
  Object.assign(selection.console, {
    serverContractVersion: uiPackage.inariServerSpecVersion,
    serverContractSourceTag: `v${uiPackage.inariServerSpecVersion}`,
    serverContractSourceSha: contractRelease.sourceSha,
  });
  selection.agent.chartVersion = versions.agent;
  for (const [field, ref] of Object.entries(artifactReferences(selection))) {
    const [componentName, key] = field.split(".");
    selection[componentName][key] = await io.resolveDigest(ref);
  }
  await verifyAgentChart(selection, io);
  try {
    await io.verifyConsoleContract(selection.console);
  } catch (error) {
    throw new Error(`console server contract snapshot verification failed: ${error.message}`);
  }
  return selection;
}

async function verifySelection(selection, io) {
  const releases = {};
  for (const name of ["server", "agent", "console"]) {
    releases[name] = await verifyStableRelease(name, REPOSITORIES[name], selection[name], io);
  }
  releases.consoleContract = await verifyStableRelease(
    "console server contract",
    REPOSITORIES.server,
    {
      sourceTag: selection.console.serverContractSourceTag,
      sourceSha: selection.console.serverContractSourceSha,
    },
    io,
  );
  for (const [field, ref] of Object.entries(artifactReferences(selection))) {
    const [componentName, key] = field.split(".");
    const actual = await io.resolveDigest(ref);
    const expected = selection[componentName][key];
    if (actual !== expected) {
      throw new Error(`${ref} digest changed between resolution and execution: ${actual} != ${expected}`);
    }
  }
  return releases;
}

function componentEvidence(selection, releases) {
  const refs = artifactReferences(selection);
  return {
    server: {
      ...selection.server,
      releaseUrl: releases.server.releaseUrl,
      imageRef: `${refs["server.imageDigest"]}@${selection.server.imageDigest}`,
      kubeproxyRef: `${refs["server.kubeproxyDigest"]}@${selection.server.kubeproxyDigest}`,
      openApiRef: `${refs["server.openApiDigest"]}@${selection.server.openApiDigest}`,
    },
    agent: {
      ...selection.agent,
      releaseUrl: releases.agent.releaseUrl,
      imageRef: `${refs["agent.imageDigest"]}@${selection.agent.imageDigest}`,
      chartRef: `${refs["agent.chartDigest"]}@${selection.agent.chartDigest}`,
    },
    console: {
      ...selection.console,
      releaseUrl: releases.console.releaseUrl,
      bundleRef: `${refs["console.bundleDigest"]}@${selection.console.bundleDigest}`,
      serverContract: selection.console.serverContractVersion,
      serverContractReleaseUrl: releases.consoleContract.releaseUrl,
      serverContractOpenApiRef: `${refs["console.serverContractOpenApiDigest"]}@${selection.console.serverContractOpenApiDigest}`,
    },
  };
}

export async function resolveRelease(input, io) {
  const channel = input.channel;
  if (!["rc", "stable"].includes(channel)) throw new Error("channel must be rc or stable");
  if (!SHA.test(input.bundleRef || "")) throw new Error("resolution requires a full bundle commit");
  if (!SHA.test(input.testsRef || "")) throw new Error("resolution requires a full test-control commit (tests-ref)");
  const bundleRef = input.bundleRef;
  const bundle = await readBundle(io, bundleRef, channel);
  const selection = await resolveSelection({
    server: bundle.charts["inari-server"].appVersion,
    agent: bundle.agentRecommended,
    console: bundle.charts["inari-console"].appVersion,
  }, io);
  checkBundleSelection(bundle, selection);
  const releases = await verifySelection(selection, io);
  const candidate = {
    schemaVersion: 1,
    resolverVersion: 5,
    channel,
    componentChannel: "stable",
    runContext: input.runContext || {},
    bundle: { sourceSha: bundleRef, charts: bundle.charts },
    testControl: { sourceSha: input.testsRef },
    ...componentEvidence(selection, releases),
  };
  const identity = { ...candidate };
  delete identity.runContext;
  candidate.candidateId = sha256(canonicalJson(identity));
  return candidate;
}

export function releaseMarkdown(candidate) {
  const rows = [
    ["server", candidate.server.version, candidate.server.sourceSha, candidate.server.imageDigest],
    ["kubeproxy", candidate.server.version, candidate.server.sourceSha, candidate.server.kubeproxyDigest],
    ["server OpenAPI", candidate.server.version, candidate.server.sourceSha, candidate.server.openApiDigest],
    ["agent", candidate.agent.version, candidate.agent.sourceSha, candidate.agent.imageDigest],
    ["agent chart", candidate.agent.chartVersion, candidate.agent.sourceSha, candidate.agent.chartDigest],
    ["console", candidate.console.version, candidate.console.sourceSha, candidate.console.bundleDigest],
    ["contract OpenAPI", candidate.console.serverContractVersion, candidate.console.serverContractSourceSha, candidate.console.serverContractOpenApiDigest],
  ];
  return [
    `### ${candidate.channel.toUpperCase()} release validation`,
    "",
    `- **Candidate ID:** \`${candidate.candidateId}\``,
    "- **Component channel:** `STABLE` (only bundle charts use the release channel)",
    `- **Bundle source:** \`${candidate.bundle.sourceSha}\``,
    `- **Test control:** \`${candidate.testControl.sourceSha}\``,
    `- **UI/server contract:** \`${candidate.console.serverContract}\``,
    "",
    "| Artifact | Version | Source SHA | Digest |",
    "|---|---|---|---|",
    ...rows.map(([name, version, sha, digest]) => `| ${name} | \`${version}\` | \`${sha}\` | \`${digest}\` |`),
    "",
  ].join("\n");
}

export function createReleaseResult(candidate, outcome) {
  if (!["success", "failure", "cancelled"].includes(outcome.conclusion)) {
    throw new Error("release result conclusion must be success, failure, or cancelled");
  }
  if (!["success", "failure", "cancelled", "skipped"].includes(outcome.integration)) {
    throw new Error("release result integration must be success, failure, cancelled, or skipped");
  }
  if (outcome.conclusion === "success") {
    if (!["success", "skipped"].includes(outcome.integration) || !outcome.argoName || !outcome.argoUid || !outcome.s3Prefix) {
      throw new Error("successful result requires successful/skipped integration and complete Argo evidence");
    }
  }
  const runId = String(outcome.runId || candidate.runContext?.runId || "");
  const runAttempt = String(outcome.runAttempt || candidate.runContext?.runAttempt || "");
  if (!runId || !runAttempt) throw new Error("release result requires run ID and attempt");
  return {
    schemaVersion: 1,
    candidateId: candidate.candidateId,
    headSha: candidate.bundle.sourceSha,
    testControl: candidate.testControl,
    pullRequest: candidate.runContext?.pullRequest ?? null,
    runId,
    runAttempt,
    conclusion: outcome.conclusion,
    integration: outcome.integration,
    argo: {
      name: outcome.argoName || "",
      uid: outcome.argoUid || "",
      s3Prefix: outcome.s3Prefix || "",
    },
    evidenceHashes: outcome.evidenceHashes || {},
  };
}

export function makeIo(bundleRoot) {
  const run = async (command, args, options = {}) => {
    const { stdout } = await execFile(command, args, { maxBuffer: 16 * 1024 * 1024, ...options });
    return stdout.trim();
  };
  const resolveSourceTag = async (repository, tag) => {
    const output = await run("git", ["ls-remote", "--exit-code", repository, `refs/tags/${tag}`, `refs/tags/${tag}^{}`]);
    const lines = output.split("\n").filter(Boolean).map((line) => line.split(/\s+/));
    const dereferenced = lines.find((line) => line[1] === `refs/tags/${tag}^{}`);
    const selected = dereferenced || lines.find((line) => line[1] === `refs/tags/${tag}`);
    if (!selected || !SHA.test(selected[0])) throw new Error(`tag ${tag} did not resolve to a commit`);
    return selected[0];
  };
  return {
    async resolveStableRelease(repository, tag) {
      const url = new URL(repository);
      const [owner, repo] = url.pathname.replace(/^\//, "").replace(/\.git$/, "").split("/");
      const release = JSON.parse(await run("gh", ["api", `repos/${owner}/${repo}/releases/tags/${tag}`]));
      return {
        draft: release.draft,
        prerelease: release.prerelease,
        sourceSha: await resolveSourceTag(repository, tag),
        releaseUrl: release.html_url,
      };
    },
    async resolveDigest(ref) {
      const digest = await run("oras", ["resolve", ref]);
      if (!DIGEST.test(digest)) throw new Error(`ORAS returned invalid digest for ${ref}`);
      return digest;
    },
    async readBundle(ref, path) {
      return run("git", ["-C", bundleRoot, "show", `${ref}:${path}`]);
    },
    async readUiPackage(sha) {
      const directory = await mkdtemp(join(tmpdir(), "inari-release-ui-"));
      try {
        await run("git", ["clone", "--quiet", "--filter=blob:none", "--no-checkout", REPOSITORIES.console, directory]);
        const text = await run("git", ["-C", directory, "show", `${sha}:package.json`]);
        return JSON.parse(text);
      } finally {
        await removeTempTree(directory);
      }
    },
    async verifyConsoleContract(consoleSelection) {
      const directory = await mkdtemp(join(tmpdir(), "inari-release-contract-"));
      try {
        const ui = join(directory, "ui");
        const artifact = join(directory, "artifact");
        await run("git", ["clone", "--quiet", "--filter=blob:none", "--no-checkout", REPOSITORIES.console, ui]);
        await run("git", ["-C", ui, "checkout", "--quiet", consoleSelection.sourceSha]);
        await mkdir(artifact);
        const ref = `ghcr.io/7k-inari/inari-server-openapi@${consoleSelection.serverContractOpenApiDigest}`;
        await run("oras", ["pull", ref, "--output", artifact]);
        let spec = join(artifact, "dist/openapi.yaml");
        try {
          await readFile(spec);
        } catch {
          spec = join(artifact, "openapi.yaml");
          await readFile(spec);
        }
        await run("sh", [join(ui, "scripts/check-api-drift.sh")], {
          env: { ...process.env, DRIFT_SPEC_FILE: spec },
        });
      } finally {
        await removeTempTree(directory);
      }
    },
    async readAgentChart(ref) {
      const directory = await mkdtemp(join(tmpdir(), "inari-release-agent-chart-"));
      try {
        const manifest = JSON.parse(await run("oras", ["manifest", "fetch", ref]));
        if (!Array.isArray(manifest.layers) || manifest.layers.length !== 1 || !DIGEST.test(manifest.layers[0].digest)) {
          throw new Error(`expected one digest-addressed Helm layer in ${ref}`);
        }
        const repository = ref.slice(0, ref.indexOf("@"));
        const packagePath = join(directory, "inari-agent-chart.tgz");
        await run("oras", ["blob", "fetch", `${repository}@${manifest.layers[0].digest}`, "--output", packagePath]);
        const text = await run("helm", ["show", "chart", packagePath]);
        return {
          version: scalar(text, "version", ref),
          appVersion: scalar(text, "appVersion", ref),
        };
      } finally {
        await removeTempTree(directory);
      }
    },
  };
}

function parseArgs(argv, allowed) {
  const result = {};
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (!arg.startsWith("--")) throw new Error(`unexpected argument ${arg}`);
    const key = arg.slice(2);
    if (!allowed.has(key)) throw new Error(`unsupported option --${key}`);
    const value = argv[index + 1];
    if (!value || value.startsWith("--")) throw new Error(`--${key} requires a value`);
    result[key] = value;
    index += 1;
  }
  return result;
}

async function main() {
  const [command, ...rest] = process.argv.slice(2);
  if (command === "result") {
    const args = parseArgs(rest, new Set(["candidate", "output"]));
    const bytes = await readFile(args.candidate || "candidate.json");
    const candidate = JSON.parse(bytes.toString("utf8"));
    const result = createReleaseResult(candidate, {
      conclusion: process.env.RESULT_CONCLUSION || "failure",
      integration: process.env.RESULT_INTEGRATION || "failure",
      argoName: process.env.ARGO_NAME || "",
      argoUid: process.env.ARGO_UID || "",
      s3Prefix: process.env.ARGO_UID ? `e2e/${process.env.ARGO_UID}/` : "",
      evidenceHashes: { "candidate.json": sha256(bytes) },
    });
    const output = args.output || "candidate-result.json";
    await writeFile(output, `${canonicalJson(result)}\n`);
    console.log(`candidate-result-file=${output}`);
    return;
  }
  if (command !== "resolve") {
    throw new Error("usage: release-resolve.sh {resolve|result} [options]");
  }
  const args = parseArgs(rest, new Set(["bundle-root", "channel", "bundle-ref", "tests-ref", "output", "summary"]));
  const bundleRoot = resolve(args["bundle-root"] || dirname(dirname(fileURLToPath(import.meta.url))));
  const runContext = {
    ...(process.env.GITHUB_RUN_ID ? { runId: process.env.GITHUB_RUN_ID } : {}),
    ...(process.env.GITHUB_RUN_ATTEMPT ? { runAttempt: process.env.GITHUB_RUN_ATTEMPT } : {}),
    ...(process.env.GITHUB_PR_NUMBER ? { pullRequest: Number(process.env.GITHUB_PR_NUMBER) } : {}),
  };
  const candidate = await resolveRelease({
    channel: args.channel || "rc",
    bundleRef: args["bundle-ref"],
    testsRef: args["tests-ref"],
    runContext,
  }, makeIo(bundleRoot));
  const output = args.output || "release-candidate.json";
  await writeFile(output, `${canonicalJson(candidate)}\n`);
  if (args.summary) await writeFile(args.summary, releaseMarkdown(candidate));
  console.log(`candidate-id=${candidate.candidateId}`);
  console.log(`candidate-file=${output}`);
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  main().catch((error) => {
    console.error(`release-resolve: ${error.message}`);
    process.exitCode = 1;
  });
}
