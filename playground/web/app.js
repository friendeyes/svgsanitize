// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0
"use strict";

(() => {
  const RUN_LIMIT_MS = 5000;
  const LOAD_LIMIT_MS = 30000;
  const PAUSE_MS = 300;
  const LONGEST_INPUT = 2 * 1024 * 1024;

  const EXAMPLES = [
    { file: "script.svg.txt", label: "Script and onload" },
    { file: "handlers-and-links.svg.txt", label: "Handlers and javascript: links" },
    { file: "foreign-object.svg.txt", label: "HTML in foreignObject" },
    { file: "outside-requests.svg.txt", label: "Outside requests" },
    { file: "entity-bomb.svg.txt", label: "Entity bomb" },
    { file: "reference-bomb.svg.txt", label: "Reference bomb" },
    { file: "no-namespace.svg.txt", label: "Copied from HTML" },
    { file: "embedded-images.svg.txt", label: "Embedded images" },
    { file: "banner.svg.txt", label: "A clean banner" },
  ];

  const EMPTY = "Paste an SVG or pick an example.";
  const TOO_LONG = "This page takes up to 2 MiB.";

  const encoder = new TextEncoder();

  const byId = (id) => document.getElementById(id);
  const build = document.querySelector('meta[name="build"]').content;
  const input = byId("input");
  const inputNote = byId("input-note");
  const inputLimit = byId("input-limit");
  const allowRasterImages = byId("allow-raster-images");
  const acceptMissingNamespace = byId("accept-missing-namespace");
  const status = byId("status");
  const pageLimit = byId("page-limit");
  const defaultLimit = byId("default-limit");
  const retry = byId("retry");
  const result = byId("result");
  const preview = byId("preview");
  const previewNote = byId("preview-note");
  const output = byId("output");
  const summary = byId("summary");
  const report = byId("report");
  const rows = byId("rows");
  const version = byId("version");

  let worker = null;
  let ready = false;
  let loadTimer = 0;
  let runTimer = 0;
  let pauseTimer = 0;
  let lastId = 0;
  let runningId = 0;
  let wanted = null;
  let previewURL = "";

  function isTooLong(text) {
    if (text.length > LONGEST_INPUT) {
      return true;
    }
    return text.length * 3 > LONGEST_INPUT && encoder.encode(text).length > LONGEST_INPUT;
  }

  function say(text, kind, limit) {
    status.textContent = text;
    status.dataset.kind = kind;
    pageLimit.hidden = limit !== pageLimit;
    defaultLimit.hidden = limit !== defaultLimit;
  }

  function noteOnInput(text) {
    inputNote.textContent = text;
    inputLimit.hidden = text !== TOO_LONG;
  }

  function startWorker(quietly) {
    retry.hidden = true;
    if (!quietly) {
      say("Loading the sanitizer.", "loading");
    }
    worker = new Worker("worker.js?v=" + encodeURIComponent(build));
    worker.onmessage = onMessage;
    worker.onerror = (event) => {
      event.preventDefault();
      if (ready) {
        stoppedOnThisInput("The sanitizer stopped on this input. It was restarted.");
      } else {
        loadFailed("it could not be started");
      }
    };
    loadTimer = setTimeout(() => loadFailed("it took too long"), LOAD_LIMIT_MS);
  }

  function stopWorker() {
    clearTimeout(loadTimer);
    clearTimeout(runTimer);
    if (worker) {
      worker.onmessage = null;
      worker.onerror = null;
      worker.terminate();
      worker = null;
    }
    ready = false;
    runningId = 0;
  }

  function loadFailed(reason) {
    stopWorker();
    showNothing();
    say("The sanitizer did not load: " + reason + ".", "error");
    retry.hidden = false;
  }

  function stoppedOnThisInput(text) {
    stopWorker();
    wanted = null;
    showNothing();
    say(text, "error");
    startWorker(true);
  }

  function timedOut() {
    const stopped = runningId;
    if (wanted && wanted.id !== stopped) {
      stopWorker();
      startWorker(true);
      return;
    }
    stoppedOnThisInput("Stopped after 5 seconds. The sanitizer was restarted.");
  }

  function onMessage(event) {
    const message = event.data;
    if (message.type === "ready") {
      clearTimeout(loadTimer);
      ready = true;
      version.textContent = "svgsanitize " + message.version;
      if (wanted) {
        send();
      } else if (status.dataset.kind === "loading") {
        say(EMPTY, "empty");
      }
      return;
    }
    if (message.type === "failed") {
      loadFailed(message.message);
      return;
    }
    if (message.id !== runningId) {
      return;
    }
    clearTimeout(runTimer);
    runningId = 0;
    if (message.type === "crashed") {
      stoppedOnThisInput("The sanitizer stopped on this input. It was restarted.");
      return;
    }
    if (!wanted) {
      return;
    }
    if (wanted.id !== message.id) {
      send();
      return;
    }
    show(message.result);
  }

  function send() {
    runningId = wanted.id;
    worker.postMessage(wanted);
    runTimer = setTimeout(timedOut, RUN_LIMIT_MS);
  }

  function request() {
    clearTimeout(pauseTimer);
    const text = input.value;
    if (isTooLong(text)) {
      wanted = null;
      showNothing();
      say(TOO_LONG, "error", pageLimit);
      return;
    }
    if (text.trim() === "") {
      wanted = null;
      showNothing();
      if (ready) {
        say(EMPTY, "empty");
      }
      return;
    }
    wanted = {
      id: ++lastId,
      input: text,
      allowRasterImages: allowRasterImages.checked,
      acceptMissingNamespace: acceptMissingNamespace.checked,
    };
    if (ready && runningId === 0) {
      send();
    }
  }

  function forgetPreview() {
    if (previewURL) {
      URL.revokeObjectURL(previewURL);
      previewURL = "";
    }
  }

  function showNothing() {
    result.hidden = true;
    forgetPreview();
    preview.removeAttribute("src");
    previewNote.textContent = "";
    output.textContent = "";
    summary.textContent = "";
    rows.replaceChildren();
  }

  function cell(text, isNumber) {
    const td = document.createElement("td");
    td.textContent = String(text);
    if (isNumber) {
      td.className = "number";
    }
    return td;
  }

  function row(removal) {
    const tr = document.createElement("tr");
    tr.append(
      cell(removal.kind),
      cell(removal.name),
      cell(removal.reason),
      cell(removal.line, true),
      cell(removal.column, true),
    );
    return tr;
  }

  function leftOut(listed, omitted) {
    const total = listed + omitted;
    if (total === 0) {
      return "Nothing was left out.";
    }
    const count = total === 1 ? "1 thing was left out." : total + " things were left out.";
    return omitted === 0 ? count : count + " " + omitted + " of them are not listed.";
  }

  function show(sanitized) {
    if (sanitized.refused) {
      showNothing();
      say("Refused: " + sanitized.refused, "error", sanitized.adjustable ? defaultLimit : null);
      return;
    }
    const text = leftOut(sanitized.removals.length, sanitized.omitted);
    say("Sanitized. " + text, "done");

    forgetPreview();
    previewNote.textContent = "";
    previewURL = URL.createObjectURL(new Blob([sanitized.output], { type: "image/svg+xml" }));
    preview.src = previewURL;

    output.textContent = sanitized.output;
    summary.textContent = text;
    rows.replaceChildren(...sanitized.removals.map(row));
    report.hidden = sanitized.removals.length === 0;
    result.hidden = false;
  }

  function refuseWhenTooLong(event, text) {
    if (isTooLong(text)) {
      event.preventDefault();
      noteOnInput(TOO_LONG);
    }
  }

  async function loadExample(example) {
    try {
      const response = await fetch("examples/" + example.file + "?v=" + encodeURIComponent(build));
      if (!response.ok) {
        throw new Error(String(response.status));
      }
      input.value = await response.text();
      noteOnInput("");
      request();
    } catch (error) {
      noteOnInput("The example could not be loaded.");
    }
  }

  for (const example of EXAMPLES) {
    const item = document.createElement("li");
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = example.label;
    button.addEventListener("click", () => loadExample(example));
    item.append(button);
    byId("examples").append(item);
  }

  input.addEventListener("input", () => {
    noteOnInput("");
    clearTimeout(pauseTimer);
    pauseTimer = setTimeout(request, PAUSE_MS);
  });
  input.addEventListener("paste", (event) => {
    refuseWhenTooLong(event, event.clipboardData ? event.clipboardData.getData("text") : "");
  });
  input.addEventListener("drop", (event) => {
    refuseWhenTooLong(event, event.dataTransfer ? event.dataTransfer.getData("text") : "");
  });
  allowRasterImages.addEventListener("change", request);
  acceptMissingNamespace.addEventListener("change", request);
  retry.addEventListener("click", () => startWorker(false));
  preview.addEventListener("error", () => {
    if (previewURL) {
      previewNote.textContent = "The browser could not draw this output.";
    }
  });

  startWorker(false);
})();
