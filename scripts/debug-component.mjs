#!/usr/bin/env node
import { execFile as execFileCallback } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { promisify } from "node:util";

import { canonicalJson } from "./release-resolve.mjs";

const execFile = promisify(execFileCallback);
const SHA = /^[a-f0-9]{40}$/;
const DIGEST = /^sha256:[a-f0-9]{64}$/;
const TAG = /^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$/;
const COMPONENTS = {
  server: {
    repository: "ghcr.io/7k-inari/inari-server",
    sourceRepository: "https://github.com/7K-Inari/inari-server.git",
    digestField: "imageDigest",
    referenceField: "imageRef",
  },
  agent: {
    repository: "ghcr.io/7k-inari/inari-agent",
    sourceRepository: "https://github.com/7K-Inari/inari-agent.git",
    digestField: "imageDigest",
    referenceField: "imageRef",
  },
  console: {
    repository: "ghcr.io/7k-inari/inari-ui-bundle",
    sourceRepository: "https://github.com/7K-Inari/inari-ui.git",
    digestField: "bundleDigest",
    referenceField: "bundleRef",
  },
};

function sha256(value) {
  return `sha256:${createHash("sha256").update(value).digest("hex")}`;
}

function parseOverride(component, reference) {
  const definition = COMPONENTS[component];
  if (!definition) throw new Error("component must be exactly one of server, agent, or console");
  if (typeof reference !== "string") throw new Error("override requires exact tag@digest");
  const separator = reference.lastIndexOf("@");
  const prefix = `${definition.repository}:`;
  if (separator < 0 || !reference.startsWith(prefix)) {
    throw new Error(`${component} override must be ${prefix}tag@digest`);
  }
  const tag = reference.slice(prefix.length, separator);
  const digest = reference.slice(separator + 1);
  if (!TAG.test(tag) || !DIGEST.test(digest)) {
    throw new Error(`${component} override must use exact tag@digest with a sha256 digest`);
  }
  return { definition, tag, digest };
}

function parseAgentChart(reference) {
  const prefix = "ghcr.io/7k-inari/charts/inari-agent:";
  if (typeof reference !== "string" || !reference.startsWith(prefix)) {
    throw new Error("agent override requires a matching chart tag@digest override");
  }
  const separator = reference.lastIndexOf("@");
  const tag = reference.slice(prefix.length, separator);
  const digest = reference.slice(separator + 1);
  if (separator < 0 || !TAG.test(tag) || !DIGEST.test(digest)) {
    throw new Error("agent chart override must use exact tag@digest with a sha256 digest");
  }
  return { tag, digest };
}

export async function createDebugCandidate(base, input, io) {
  if (!base || base.resolverVersion !== 5 || base.componentChannel !== "stable") {
    throw new Error("base candidate must come from direct stable-pin resolution");
  }
  if (!SHA.test(base.bundle?.sourceSha || "") || !DIGEST.test(base.candidateId || "")) {
    throw new Error("base candidate has invalid identity");
  }
  const { definition, tag, digest } = parseOverride(input.component, input.overrideRef);
  if (!SHA.test(input.sourceSha || "")) throw new Error("override sourceSha must be a full lowercase commit");
  if (input.sourceTag && !TAG.test(input.sourceTag)) throw new Error("override sourceTag is invalid");
  if (!SHA.test(input.controlSha || "")) throw new Error("resolver control SHA must be a full commit");
  if (base.testControl?.sourceSha !== input.controlSha) {
    throw new Error("base candidate test-control SHA does not match the debug resolver");
  }
  if (input.controlRef !== "refs/heads/main") throw new Error("debug resolver control must be on main");
  if (input.event !== "workflow_dispatch") throw new Error("debug override requires workflow_dispatch");
  if (typeof input.reason !== "string" || !input.reason.trim() || input.reason.length > 200 || /[\r\n]/.test(input.reason)) {
    throw new Error("debug reason must be one non-empty line of at most 200 characters");
  }

  const actual = await io.resolveDigest(`${definition.repository}:${tag}`);
  if (actual !== digest) {
    throw new Error(`${definition.repository}:${tag} moved to ${actual}, expected ${digest}`);
  }
  await io.verifyArtifactSource({
    ref: input.overrideRef,
    repository: definition.repository,
    sourceRepository: definition.sourceRepository,
    sourceSha: input.sourceSha,
    sourceTag: input.sourceTag,
  });

  let agentChart;
  if (input.component === "agent") {
    agentChart = parseAgentChart(input.chartRef);
    const agentVersion = tag.replace(/^v/, "");
    if (agentChart.tag !== agentVersion) {
      throw new Error(`agent chart version ${agentChart.tag} does not match image version ${agentVersion}`);
    }
    const actualChartDigest = await io.resolveDigest(`ghcr.io/7k-inari/charts/inari-agent:${agentChart.tag}`);
    if (actualChartDigest !== agentChart.digest) {
      throw new Error(`agent chart tag ${agentChart.tag} moved to ${actualChartDigest}, expected ${agentChart.digest}`);
    }
    const chart = await io.readAgentChart(input.chartRef);
    if (chart.version !== agentChart.tag || chart.appVersion !== tag) {
      throw new Error(`agent chart version/appVersion ${chart.version}/${chart.appVersion} does not match ${agentChart.tag}/${tag}`);
    }
  } else if (input.chartRef) {
    throw new Error("chartRef is accepted only for an agent override");
  }

  const debugCandidate = structuredClone(base);
  const component = debugCandidate[input.component];
  component.version = input.component === "agent" ? tag.replace(/^v/, "") : tag;
  component.sourceSha = input.sourceSha;
  component.sourceTag = input.sourceTag || "";
  component.releaseUrl = "";
  component[definition.digestField] = digest;
  component[definition.referenceField] = input.overrideRef;
  if (agentChart) {
    component.chartVersion = agentChart.tag;
    component.chartDigest = agentChart.digest;
    component.chartRef = input.chartRef;
  }
  debugCandidate.componentChannel = "debug";
  debugCandidate.runContext = {
    ...debugCandidate.runContext,
    manual: true,
    event: input.event,
    workflowRef: input.workflowRef,
    resolverControlRef: input.controlRef,
    resolverControlSha: input.controlSha,
    mode: "smoke",
    debugReason: input.reason,
    releaseCredit: false,
  };
  debugCandidate.debug = {
    schemaVersion: 1,
    baseCandidateId: base.candidateId,
    overriddenComponents: [input.component],
    resolverControlSha: input.controlSha,
    releaseCredit: false,
  };
  delete debugCandidate.candidateId;
  const identity = { ...debugCandidate };
  delete identity.runContext;
  debugCandidate.candidateId = sha256(canonicalJson(identity));
  return {
    debugCandidate,
    restoreCandidate: structuredClone(base),
  };
}

export function makeDebugIo() {
  const run = async (command, args) => {
    const { stdout } = await execFile(command, args, { maxBuffer: 16 * 1024 * 1024 });
    return stdout.trim();
  };
  const resolveSourceTag = async (repository, tag) => {
    const output = await run("git", ["ls-remote", "--exit-code", repository, `refs/tags/${tag}`, `refs/tags/${tag}^{}`]);
    const lines = output.split("\n").filter(Boolean).map((line) => line.split(/\s+/));
    const dereferenced = lines.find((line) => line[1] === `refs/tags/${tag}^{}`);
    const selected = dereferenced || lines.find((line) => line[1] === `refs/tags/${tag}`);
    if (!selected || !SHA.test(selected[0])) throw new Error(`source tag ${tag} did not resolve to a full commit`);
    return selected[0];
  };
  return {
    async resolveDigest(ref) {
      const digest = await run("oras", ["resolve", ref]);
      if (!DIGEST.test(digest)) throw new Error(`ORAS returned invalid digest for ${ref}`);
      return digest;
    },
    async verifyArtifactSource({ ref, repository, sourceRepository, sourceSha, sourceTag }) {
      const directory = await mkdtemp(join(tmpdir(), "inari-debug-revision-"));
      try {
        const manifest = JSON.parse(await run("oras", ["manifest", "fetch", ref]));
        let config = {};
        if (manifest.config && DIGEST.test(manifest.config.digest || "")) {
          const configPath = join(directory, "config.json");
          await run("oras", ["blob", "fetch", `${repository}@${manifest.config.digest}`, "--output", configPath]);
          config = JSON.parse(await readFile(configPath, "utf8"));
        }
        const revision = config.revision
          || config["org.opencontainers.image.revision"]
          || manifest.revision
          || manifest["org.opencontainers.image.revision"]
          || manifest.annotations?.["org.opencontainers.image.revision"]
          || "";
        if (!revision) {
          if (!sourceTag) throw new Error("OCI source revision is missing and no sourceTag fallback was supplied");
          const actual = await resolveSourceTag(sourceRepository, sourceTag);
          if (actual !== sourceSha) {
            throw new Error(`source tag ${sourceTag} resolves to ${actual}, not ${sourceSha}`);
          }
          return;
        }
        if (revision !== sourceSha) {
          throw new Error(`OCI source revision ${revision} does not match ${sourceSha}`);
        }
      } finally {
        await rm(directory, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
      }
    },
    async readAgentChart(ref) {
      const directory = await mkdtemp(join(tmpdir(), "inari-debug-agent-chart-"));
      try {
        const manifest = JSON.parse(await run("oras", ["manifest", "fetch", ref]));
        if (!Array.isArray(manifest.layers) || manifest.layers.length !== 1 || !DIGEST.test(manifest.layers[0].digest)) {
          throw new Error("agent chart must contain exactly one digest-addressed Helm layer");
        }
        const repository = ref.slice(0, ref.indexOf("@"));
        const packagePath = join(directory, "inari-agent-chart.tgz");
        await run("oras", ["blob", "fetch", `${repository}@${manifest.layers[0].digest}`, "--output", packagePath]);
        const text = await run("helm", ["show", "chart", packagePath]);
        const readScalar = (key) => {
          const match = text.match(new RegExp(`^${key}:\\s*["']?([^\\s"'#]+)`, "m"));
          if (!match) throw new Error(`agent chart is missing ${key}`);
          return match[1];
        };
        return { version: readScalar("version"), appVersion: readScalar("appVersion") };
      } finally {
        await rm(directory, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
      }
    },
  };
}

function parseArgs(argv) {
  const allowed = new Set([
    "candidate", "component", "override-ref", "chart-ref", "source-sha", "source-tag",
    "control-sha", "control-ref", "event", "workflow-ref", "reason",
    "debug-output", "restore-output",
  ]);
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
  const args = parseArgs(process.argv.slice(2));
  const base = JSON.parse(await readFile(args.candidate || "base-candidate.json", "utf8"));
  const { debugCandidate, restoreCandidate } = await createDebugCandidate(base, {
    component: args.component,
    overrideRef: args["override-ref"],
    chartRef: args["chart-ref"],
    sourceSha: args["source-sha"],
    sourceTag: args["source-tag"],
    controlSha: args["control-sha"],
    controlRef: args["control-ref"],
    event: args.event,
    workflowRef: args["workflow-ref"],
    reason: args.reason,
  }, makeDebugIo());
  await writeFile(args["debug-output"] || "debug-candidate.json", `${canonicalJson(debugCandidate)}\n`);
  await writeFile(args["restore-output"] || "restore-candidate.json", `${canonicalJson(restoreCandidate)}\n`);
  console.log(`debug-candidate-id=${debugCandidate.candidateId}`);
  console.log(`restore-candidate-id=${restoreCandidate.candidateId}`);
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  main().catch((error) => {
    console.error(`debug-component: ${error.message}`);
    process.exitCode = 1;
  });
}
