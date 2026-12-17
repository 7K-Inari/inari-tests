import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { createDebugCandidate } from "../scripts/debug-component.mjs";

const base = {
  schemaVersion: 1,
  resolverVersion: 5,
  channel: "rc",
  componentChannel: "stable",
  candidateId: `sha256:${"a".repeat(64)}`,
  runContext: { runId: "42", runAttempt: "1" },
  bundle: { sourceSha: "1".repeat(40), charts: {} },
  testControl: { sourceSha: "6".repeat(40) },
  server: {
    version: "4.1.7",
    sourceSha: "2".repeat(40),
    sourceTag: "v4.1.7",
    imageDigest: `sha256:${"b".repeat(64)}`,
    imageRef: `ghcr.io/7k-inari/inari-server:4.1.7@sha256:${"b".repeat(64)}`,
  },
  agent: {
    version: "0.7.0",
    chartVersion: "0.7.0",
    sourceSha: "3".repeat(40),
    sourceTag: "v0.7.0",
    imageDigest: `sha256:${"c".repeat(64)}`,
    imageRef: `ghcr.io/7k-inari/inari-agent:v0.7.0@sha256:${"c".repeat(64)}`,
    chartDigest: `sha256:${"d".repeat(64)}`,
    chartRef: `ghcr.io/7k-inari/charts/inari-agent:0.7.0@sha256:${"d".repeat(64)}`,
  },
  console: {
    version: "2.2.0",
    sourceSha: "4".repeat(40),
    sourceTag: "v2.2.0",
    bundleDigest: `sha256:${"e".repeat(64)}`,
    bundleRef: `ghcr.io/7k-inari/inari-ui-bundle:2.2.0@sha256:${"e".repeat(64)}`,
  },
};

function input(component, overrideRef, chartRef = "") {
  return {
    component,
    overrideRef,
    chartRef,
    sourceSha: "5".repeat(40),
    sourceTag: "edge-test",
    controlSha: "6".repeat(40),
    controlRef: "refs/heads/main",
    event: "workflow_dispatch",
    workflowRef: "7K-Inari/inari-tests/.github/workflows/debug-component.yaml@refs/heads/main",
    reason: "diagnose one immutable component",
  };
}

function io(expectedDigest, sourceSha = "5".repeat(40), chart = null) {
  return {
    async resolveDigest() { return expectedDigest; },
    async verifyArtifactSource({ sourceSha: actual }) {
      if (actual !== sourceSha) throw new Error("sourceSha mismatch");
    },
    async readAgentChart() {
      if (!chart) throw new Error("unexpected chart read");
      return chart;
    },
  };
}

describe("single-component diagnostic override", () => {
  it("changes only the selected server artifact and preserves a byte-equivalent base for restoration", async () => {
    const digest = `sha256:${"f".repeat(64)}`;
    const overrideRef = `ghcr.io/7k-inari/inari-server:edge-test@${digest}`;
    const { debugCandidate, restoreCandidate } = await createDebugCandidate(base, input("server", overrideRef), io(digest));

    assert.equal(debugCandidate.componentChannel, "debug");
    assert.equal(debugCandidate.server.imageRef, overrideRef);
    assert.equal(debugCandidate.server.imageDigest, digest);
    assert.equal(debugCandidate.server.sourceSha, "5".repeat(40));
    assert.deepEqual(debugCandidate.agent, base.agent);
    assert.deepEqual(debugCandidate.console, base.console);
    assert.deepEqual(restoreCandidate, base);
    assert.equal(debugCandidate.debug.baseCandidateId, base.candidateId);
    assert.deepEqual(debugCandidate.debug.overriddenComponents, ["server"]);
    assert.equal(debugCandidate.debug.releaseCredit, false);
    assert.equal(debugCandidate.runContext.releaseCredit, false);
    assert.notEqual(debugCandidate.candidateId, base.candidateId);
  });

  it("requires and applies a matching agent image and chart override", async () => {
    const digest = `sha256:${"0".repeat(64)}`;
    const overrideRef = `ghcr.io/7k-inari/inari-agent:v0.7.1-edge.1@${digest}`;
    const chartRef = `ghcr.io/7k-inari/charts/inari-agent:0.7.1-edge.1@${digest}`;
    await assert.rejects(
      createDebugCandidate(base, input("agent", overrideRef), io(digest)),
      /chart tag@digest|chartRef/,
    );
    const { debugCandidate, restoreCandidate } = await createDebugCandidate(
      base,
      input("agent", overrideRef, chartRef),
      io(digest, "5".repeat(40), { version: "0.7.1-edge.1", appVersion: "v0.7.1-edge.1" }),
    );
    assert.equal(debugCandidate.agent.imageRef, overrideRef);
    assert.equal(debugCandidate.agent.chartRef, chartRef);
    assert.equal(debugCandidate.agent.version, "0.7.1-edge.1");
    assert.equal(debugCandidate.agent.chartVersion, "0.7.1-edge.1");
    assert.deepEqual(restoreCandidate, base);
    await assert.rejects(
      createDebugCandidate(
        base,
        input("agent", overrideRef, chartRef),
        io(digest, "5".repeat(40), { version: "0.7.1-edge.1", appVersion: "v0.7.0" }),
      ),
      /version\/appVersion.*does not match/,
    );
  });

  it("rejects tag-only references and moved tags", async () => {
    await assert.rejects(
      createDebugCandidate(base, input("server", "ghcr.io/7k-inari/inari-server:edge-test"), io(`sha256:${"f".repeat(64)}`)),
      /tag@digest/,
    );
    const expected = `sha256:${"f".repeat(64)}`;
    await assert.rejects(
      createDebugCandidate(base, input("server", `ghcr.io/7k-inari/inari-server:edge-test@${expected}`), io(`sha256:${"9".repeat(64)}`)),
      /moved/,
    );
  });

  it("rejects unsafe provenance and unsupported components before changing the base", async () => {
    const digest = `sha256:${"f".repeat(64)}`;
    await assert.rejects(
      createDebugCandidate(base, input("server", `ghcr.io/7k-inari/inari-server:edge-test@${digest}`), io(digest, "9".repeat(40))),
      /sourceSha/,
    );
    await assert.rejects(
      createDebugCandidate(base, input("platform", `ghcr.io/7k-inari/inari-server:edge-test@${digest}`), io(digest)),
      /component/,
    );
  });
});
