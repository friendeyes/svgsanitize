// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0
"use strict";

importScripts("wasm_exec.js");

const build = new URL(self.location.href).searchParams.get("v") || "";
const encoder = new TextEncoder();

async function load() {
  const go = new Go();
  const response = await fetch("svgsanitize.wasm?v=" + encodeURIComponent(build));
  if (!response.ok) {
    throw new Error("the sanitizer answered " + response.status);
  }
  const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
  go.run(instance);
  if (typeof self.svgsanitizeRun !== "function") {
    throw new Error("the sanitizer did not start");
  }
  self.postMessage({ type: "ready", version: String(self.svgsanitizeVersion) });
}

self.onmessage = (event) => {
  const { id, input, allowRasterImages, acceptMissingNamespace } = event.data;
  try {
    const result = self.svgsanitizeRun(encoder.encode(input), allowRasterImages, acceptMissingNamespace);
    self.postMessage({ type: "result", id, result });
  } catch (error) {
    self.postMessage({ type: "crashed", id });
  }
};

load().catch((error) => {
  self.postMessage({ type: "failed", message: String((error && error.message) || error) });
});
