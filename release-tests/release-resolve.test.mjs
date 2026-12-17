import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  createReleaseResult,
  resolveRelease,
} from "../scripts/release-resolve.mjs";

const SHA = {
  bundle: "1".repeat(40),
  server: "2".repeat(40),
  agent: "3".repeat(40),
  console: "4".repeat(40),
  contract: "5".repeat(40),
  tests: "6".repeat(40),
};
const digest = (letter) => `sha256:${letter.repeat(64)}`;
const versions = { server: "4.1.7", agent: "0.7.0", console: "2.2.0", contract: "4.1.1" };

function expectedDigests() {
  return new Map([
    [`ghcr.io/7k-inari/inari-server:${versions.server}`, digest("a")],
    [`ghcr.io/7k-inari/inari-kubeproxy:${versions.server}`, digest("b")],
    [`ghcr.io/7k-inari/inari-server-openapi:${versions.server}`, digest("c")],
    [`ghcr.io/7k-inari/inari-agent:v${versions.agent}`, digest("d")],
    [`ghcr.io/7k-inari/charts/inari-agent:${versions.agent}`, digest("e")],
    [`ghcr.io/7k-inari/inari-ui-bundle:${versions.console}`, digest("f")],
    [`ghcr.io/7k-inari/inari-server-openapi:${versions.contract}`, digest("0")],
  ]);
}

function makeIo(overrides = {}) {
  const releases = new Map([
    [`v${versions.server}`, SHA.server],
    [`v${versions.agent}`, SHA.agent],
    [`v${versions.console}`, SHA.console],
    [`v${versions.contract}`, SHA.contract],
  ]);
  const digests = overrides.digests || expectedDigests();
  return {
    async readBundle(_ref, path) {
      if (overrides.files?.[path]) return overrides.files[path];
      if (path === "charts/inari-console/values.yaml") return `bundle:\n  tag: ${versions.console}\n`;
      if (path === "charts/inari-platform/values.yaml") return `agent:\n  recommended: "${versions.agent}"\n`;
      const match = path.match(/^charts\/([^/]+)\/Chart.yaml$/);
      assert.ok(match, `unexpected bundle read ${path}`);
      const name = match[1];
      const appVersions = {
        "inari-server": versions.server,
        "inari-console": versions.console,
        "inari-platform": "0.2.0",
        "inari-platform-graphs": "0.1.0",
      };
      return `apiVersion: v2\nname: ${name}\nversion: ${overrides.chartVersion || "1.2.3-rc.4"}\nappVersion: ${overrides.appVersions?.[name] || appVersions[name]}\nannotations:\n  inari.io/release-channel: "${overrides.releaseChannel || "rc"}"\n`;
    },
    async resolveStableRelease(_repository, tag) {
      const sourceSha = releases.get(tag);
      assert.ok(sourceSha, `unexpected release ${tag}`);
      return { draft: false, prerelease: false, sourceSha, releaseUrl: `https://example.test/${tag}` };
    },
    async readUiPackage() {
      return { inariServerSpecVersion: overrides.contractVersion || versions.contract };
    },
    async resolveDigest(ref) {
      const value = digests.get(ref);
      assert.ok(value, `unexpected digest lookup ${ref}`);
      if (overrides.driftOnSecondRead) {
        const count = (overrides.driftOnSecondRead.get(ref) || 0) + 1;
        overrides.driftOnSecondRead.set(ref, count);
        return count === 1 ? value : digest("9");
      }
      return value;
    },
    async verifyConsoleContract() {
      if (overrides.contractDrift) throw new Error("snapshot drift");
    },
    async readAgentChart() {
      return overrides.agentChart || { version: versions.agent, appVersion: `v${versions.agent}` };
    },
  };
}

describe("direct release resolution", () => {
  it("resolves exact stable components from RC chart pins without lock or normalized identity", async () => {
    const first = await resolveRelease(
      { channel: "rc", bundleRef: SHA.bundle, testsRef: SHA.tests, runContext: { runId: "42", runAttempt: "1", pullRequest: 7 } },
      makeIo(),
    );
    const rerun = await resolveRelease(
      { channel: "rc", bundleRef: SHA.bundle, testsRef: SHA.tests, runContext: { runId: "42", runAttempt: "2", pullRequest: 7 } },
      makeIo(),
    );

    assert.equal(first.componentChannel, "stable");
    assert.equal(first.resolverVersion, 5);
    assert.equal(first.bundle.sourceSha, SHA.bundle);
    assert.equal(first.testControl.sourceSha, SHA.tests);
    assert.equal(first.server.sourceSha, SHA.server);
    assert.equal(first.agent.sourceSha, SHA.agent);
    assert.equal(first.console.sourceSha, SHA.console);
    assert.equal(first.console.serverContractSourceSha, SHA.contract);
    assert.equal(first.server.imageRef, `ghcr.io/7k-inari/inari-server:${versions.server}@${digest("a")}`);
    assert.equal(first.agent.chartRef, `ghcr.io/7k-inari/charts/inari-agent:${versions.agent}@${digest("e")}`);
    assert.equal(first.bundle.charts["inari-server"].version, "1.2.3-rc.4");
    assert.equal(first.lockHash, undefined);
    assert.equal(first.promotedFrom, undefined);
    for (const chart of Object.values(first.bundle.charts)) {
      assert.equal(chart.packageDigest, undefined);
      assert.equal(chart.contentDigest, undefined);
      assert.equal(chart.candidateLockHash, undefined);
    }
    assert.match(first.candidateId, /^sha256:[a-f0-9]{64}$/);
    assert.equal(rerun.candidateId, first.candidateId);
    const otherTests = await resolveRelease(
      { channel: "rc", bundleRef: SHA.bundle, testsRef: "7".repeat(40) },
      makeIo(),
    );
    assert.notEqual(otherTests.candidateId, first.candidateId);

    const result = createReleaseResult(first, {
      conclusion: "success",
      integration: "success",
      argoName: "e2e-stack-test",
      argoUid: "uid-1",
      s3Prefix: "e2e/uid-1/",
      evidenceHashes: { "candidate.json": digest("1") },
    });
    assert.equal(result.candidateId, first.candidateId);
    assert.equal(result.lockHash, undefined);
    assert.equal(result.headSha, SHA.bundle);
    assert.equal(result.testControl.sourceSha, SHA.tests);
  });

  it("uses the same direct pin resolution for stable Release PRs", async () => {
    const io = makeIo({ chartVersion: "1.2.3", releaseChannel: "stable" });
    const candidate = await resolveRelease({ channel: "stable", bundleRef: SHA.bundle, testsRef: SHA.tests }, io);
    assert.equal(candidate.channel, "stable");
    assert.equal(candidate.bundle.charts["inari-console"].version, "1.2.3");
  });

  it("rejects component prereleases and pin mismatches", async () => {
    await assert.rejects(
      resolveRelease({ channel: "rc", bundleRef: SHA.bundle, testsRef: SHA.tests }, makeIo({ appVersions: { "inari-server": "4.1.8-rc.1" } })),
      /stable|appVersion|match/,
    );
    await assert.rejects(
      resolveRelease({ channel: "rc", bundleRef: SHA.bundle, testsRef: SHA.tests }, makeIo({ agentChart: { version: "0.7.1", appVersion: "v0.7.1" } })),
      /chart version/,
    );
  });

  it("fails closed if an artifact tag moves between resolution and verification", async () => {
    await assert.rejects(
      resolveRelease({ channel: "rc", bundleRef: SHA.bundle, testsRef: SHA.tests }, makeIo({ driftOnSecondRead: new Map() })),
      /digest.*changed|moved/,
    );
  });

  it("requires an exact bundle commit and matching channel metadata", async () => {
    await assert.rejects(resolveRelease({ channel: "rc", bundleRef: "main" }, makeIo()), /full bundle commit/);
    await assert.rejects(resolveRelease({ channel: "rc", bundleRef: SHA.bundle }, makeIo()), /test-control|test implementation|tests-ref/);
    await assert.rejects(
      resolveRelease({ channel: "rc", bundleRef: SHA.bundle, testsRef: SHA.tests }, makeIo({ releaseChannel: "stable" })),
      /release-channel/,
    );
  });
});
