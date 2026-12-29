// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from "@playwright/test";
import { AxeBuilder } from "@axe-core/playwright";

const EMPTY = "Paste an SVG or pick an example.";
const TOO_LONG = "This page takes up to 2 MiB.";
const LIMITS = "https://github.com/friendeyes/svgsanitize#limits";
const CHANGE_INPUT_LIMIT = "The library has no fixed limit: set MaxInputBytes to what you need. See the limits";
const CHANGE_DEFAULT_LIMIT = "Refused by a default limit. You can change it in Options. See the limits";

const hostile = [
  { label: "Script and onload", options: [] },
  { label: "Handlers and javascript: links", options: [] },
  { label: "HTML in foreignObject", options: [] },
  { label: "Outside requests", options: [] },
  { label: "Copied from HTML", options: ["AcceptMissingNamespace"] },
  { label: "Embedded images", options: ["AllowRasterImages"] },
  { label: "Embedded images", options: [] },
];

function watch(page) {
  const seen = { dialogs: [], outside: [], errors: [] };
  const origin = new URL(test.info().project.use.baseURL).origin;
  page.on("dialog", (dialog) => {
    seen.dialogs.push(dialog.message());
    dialog.dismiss();
  });
  page.context().on("request", (request) => {
    const url = request.url();
    if (!url.startsWith("blob:") && new URL(url).origin !== origin) {
      seen.outside.push(url);
    }
  });
  page.on("pageerror", (error) => seen.errors.push(String(error)));
  page.on("console", (message) => {
    if (message.type() === "error") {
      seen.errors.push(message.text());
    }
  });
  return seen;
}

async function open(page) {
  const seen = watch(page);
  await page.goto("./");
  await expect(page.locator("#status")).toHaveText(EMPTY);
  return seen;
}

async function pick(page, label, options = []) {
  for (const option of options) {
    await page.getByLabel(option).check();
  }
  await page.getByRole("button", { name: label, exact: true }).click();
}

async function previewIsDrawn(page) {
  await expect
    .poll(() => page.locator("#preview").evaluate((image) => image.complete && image.naturalWidth > 0))
    .toBe(true);
}

async function nothingRan(page, seen) {
  await page.waitForTimeout(250);
  expect(await page.evaluate(() => window.pwned)).toBeUndefined();
  expect(seen.dialogs).toEqual([]);
  expect(seen.outside).toEqual([]);
  expect(seen.errors).toEqual([]);
  const markup = 'svg, foreignObject, iframe, form, script:not([src]):not([type="application/ld+json"])';
  expect(await page.locator(markup).count()).toBe(0);
  expect(await page.locator("#status *, #summary *, #rows td *, #output *, #input-note *").count()).toBe(0);
}

test("starts empty, with the version it was built from and both options off", async ({ page }) => {
  await open(page);

  await expect(page.locator("#result")).toBeHidden();
  await expect(page.locator("#version")).toHaveText(/^svgsanitize (v\d+\.\d+\.\d+|[0-9a-f]{7,})/);
  await expect(page.getByLabel("AllowRasterImages")).not.toBeChecked();
  await expect(page.getByLabel("AcceptMissingNamespace")).not.toBeChecked();
  await expect(page.locator("body")).toContainText("nothing uploaded");
});

test("the header says svgsanitize by friendeyes and leads to friendeyes.com", async ({ page }) => {
  await open(page);

  await expect(page.locator("header")).toHaveText(/^\s*svgsanitize\s+by friendeyes\s+GitHub\s*$/);
  const reference = page.getByRole("link", { name: "Go reference" });
  await expect(reference).toHaveAttribute("href", "https://pkg.go.dev/github.com/friendeyes/svgsanitize");
  await expect
    .poll(() => reference.locator("img").evaluate((badge) => badge.complete && badge.naturalWidth > 0))
    .toBe(true);
  const button = page.getByRole("link", { name: "GitHub", exact: true });
  await expect(button).toHaveAttribute("href", "https://github.com/friendeyes/svgsanitize");
  await expect(button).toHaveCSS("background-color", "rgb(255, 225, 0)");
  await expect.poll(() => button.locator("img").evaluate((logo) => logo.complete && logo.naturalWidth > 0)).toBe(true);
  await expect(page.getByRole("link", { name: "by friendeyes" })).toHaveAttribute("href", "https://friendeyes.com/");
  for (const link of await page.locator('header a[href^="https://"]').all()) {
    await expect(link).toHaveAttribute("target", "_blank");
    await expect(link).toHaveAttribute("rel", "noopener");
  }
  expect(await page.locator('header a[href^="https://"]').count()).toBe(3);
  const mark = page.locator(".brand img");
  await expect.poll(() => mark.evaluate((image) => image.complete && image.naturalWidth > 0)).toBe(true);
});

test("the yellow banner says what the page does, with its version", async ({ page }) => {
  await open(page);
  const banner = page.locator(".banner");

  await expect(banner).toContainText("no server, no analytics, nothing uploaded");
  await expect(banner.locator("#version")).toHaveText(/^svgsanitize \S+$/);
  await expect(banner).toHaveCSS("background-color", "rgb(255, 225, 0)");
  await expect(banner).toHaveCSS("color", "rgb(0, 0, 0)");
  expect(await banner.locator("a, button, img").count()).toBe(0);
  const box = await banner.boundingBox();
  const panes = await page.locator(".panes").boundingBox();
  expect(box.x).toBeCloseTo(panes.x, 0);
  expect(box.width).toBeCloseTo(panes.width, 0);
  const title = await page.locator("h1").boundingBox();
  const above = box.y - (title.y + title.height);
  const below = panes.y - (box.y + box.height);
  expect(above).toBeCloseTo(below, 0);
});

test("search engines and agents are told what the page is", async ({ page, request }) => {
  await open(page);
  const address = "https://svgsanitize.friendeyes.com/";

  await expect(page).toHaveTitle("svgsanitize playground | SVG sanitizer for Go, by friendeyes");
  await expect(page.locator("h1")).toHaveText("Playground");
  await expect(page.locator('link[rel="canonical"]')).toHaveAttribute("href", address);
  await expect(page.locator('meta[name="description"]')).toHaveAttribute("content", /nothing uploaded/);
  await expect(page.locator('meta[property="og:url"]')).toHaveAttribute("content", address);
  const described = JSON.parse(await page.locator('script[type="application/ld+json"]').textContent());
  expect(described["@graph"].map((thing) => thing["@type"])).toEqual([
    "Organization",
    "WebApplication",
    "SoftwareSourceCode",
  ]);
  expect(described["@graph"][1].url).toBe(address);

  const robots = await request.get("./robots.txt");
  expect(await robots.text()).toContain(`Sitemap: ${address}sitemap.xml`);
  const sitemap = await request.get("./sitemap.xml");
  expect(await sitemap.text()).toContain(`<loc>${address}</loc>`);
  const forAgents = await request.get("./llms.txt");
  expect(forAgents.headers()["content-type"]).toMatch(/^text\/plain/);
  expect(await forAgents.text()).toMatch(/^# svgsanitize\n\n> /);
});

test("the icon has a format search engines read, at addresses that no build changes", async ({ page, request }) => {
  await open(page);

  const icons = await page
    .locator('link[rel="icon"]')
    .evaluateAll((links) => links.map((link) => [link.getAttribute("href"), link.type]));
  expect(icons).toEqual([
    ["/favicon.ico", "image/x-icon"],
    ["/favicon-96.png", "image/png"],
    ["/favicon.svg", "image/svg+xml"],
  ]);
  for (const [address] of icons) {
    expect((await request.get(address)).status(), address).toBe(200);
  }

  const png = await (await request.get("/favicon-96.png")).body();
  expect(png.subarray(1, 4).toString()).toBe("PNG");
  expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([96, 96]);
  const ico = await (await request.get("/favicon.ico")).body();
  expect([ico.readUInt16LE(0), ico.readUInt16LE(2), ico.readUInt16LE(4)]).toEqual([0, 1, 3]);
});

test("the typeface is drawn from the page's own files", async ({ page }) => {
  const seen = await open(page);

  const drawn = await page.evaluate(async () => {
    await document.fonts.ready;
    return [...document.fonts].filter((face) => face.status === "loaded").map((face) => `${face.family} ${face.weight}`);
  });

  expect(drawn.map((face) => face.replaceAll('"', "")).sort()).toEqual(["Alan Sans 300", "Alan Sans 600"]);
  expect(seen.outside).toEqual([]);
  expect(seen.errors).toEqual([]);
});

for (const example of hostile) {
  const name = example.options.length ? `${example.label} with ${example.options.join(", ")}` : example.label;

  test(`a hostile example runs no script and asks nothing from outside: ${name}`, async ({ page }) => {
    const seen = await open(page);

    await pick(page, example.label, example.options);

    await expect(page.locator("#status")).toHaveText(/^Sanitized\. \d+ things? (was|were) left out\./);
    await previewIsDrawn(page);
    await expect(page.locator("#rows tr").first()).toBeVisible();
    expect(await page.locator("#input").inputValue()).toMatch(/pwned|attacker\.example/);
    const output = await page.locator("#output").textContent();
    expect(output).not.toMatch(/pwned|attacker\.example|javascript:|<script|foreignObject|onload|onclick/);
    await nothingRan(page, seen);
  });
}

test("the report lists kind, name, reason, line and column", async ({ page }) => {
  await open(page);

  await pick(page, "Script and onload");

  await expect(page.locator("#report thead th")).toHaveText(["Kind", "Name", "Reason", "Line", "Column"]);
  await expect(page.locator("#rows tr").nth(0).locator("td")).toHaveText([
    "attribute",
    "onload",
    "not allowed",
    "1",
    "1",
  ]);
  await expect(page.locator("#rows tr").nth(1).locator("td")).toHaveText(["element", "script", "not allowed", "2", "3"]);
  await expect(page.locator("#summary")).toHaveText("2 things were left out.");
});

test("a refused document shows its error and no output", async ({ page }) => {
  const seen = await open(page);

  await pick(page, "Entity bomb");
  await expect(page.locator("#status")).toHaveText("Refused: svgsanitize: input declares entities");
  await expect(page.locator("#result")).toBeHidden();

  await pick(page, "Reference bomb");
  await expect(page.locator("#status")).toHaveText(/^Refused: svgsanitize: document is over a limit/);
  await expect(page.locator("#result")).toBeHidden();

  await nothingRan(page, seen);
});

test("AcceptMissingNamespace turns a refusal into an output", async ({ page }) => {
  await open(page);

  await pick(page, "Copied from HTML");
  await expect(page.locator("#status")).toHaveText(/^Refused: svgsanitize: root element is not svg/);

  await page.getByLabel("AcceptMissingNamespace").check();
  await expect(page.locator("#status")).toHaveText(/^Sanitized\./);
  await expect(page.locator("#output")).toContainText('xmlns="http://www.w3.org/2000/svg"');
});

test("AllowRasterImages keeps the PNG and nothing else", async ({ page }) => {
  await open(page);

  await pick(page, "Embedded images");
  await expect(page.locator("#status")).toHaveText("Sanitized. 4 things were left out.");
  await expect(page.locator("#output")).not.toContainText("<image");

  await page.getByLabel("AllowRasterImages").check();
  await expect(page.locator("#status")).toHaveText("Sanitized. 3 things were left out.");
  const output = await page.locator("#output").textContent();
  expect(output.match(/<image/g)).toHaveLength(1);
  expect(output).toContain("data:image/png;base64,");
});

test("the clean banner comes out with nothing left out", async ({ page }) => {
  const seen = await open(page);

  await pick(page, "A clean banner");

  await expect(page.locator("#status")).toHaveText("Sanitized. Nothing was left out.");
  await expect(page.locator("#report")).toBeHidden();
  await previewIsDrawn(page);
  await nothingRan(page, seen);
});

test("typing is sanitized after a pause, and emptying the box brings the empty state back", async ({ page }) => {
  await open(page);

  await page.locator("#input").fill('<svg xmlns="http://www.w3.org/2000/svg"><script>window.pwned = 1</script></svg>');
  await expect(page.locator("#status")).toHaveText("Sanitized. 1 thing was left out.");

  await page.locator("#input").fill("");
  await expect(page.locator("#status")).toHaveText(EMPTY);
  await expect(page.locator("#result")).toBeHidden();
});

test("a paste over 2 MiB is refused before it reaches the box", async ({ page, browserName }) => {
  test.skip(browserName === "webkit", "WebKit does not let a script build a paste event with data");
  await open(page);

  const accepted = await page.locator("#input").evaluate((input) => {
    const text = "a".repeat(2 * 1024 * 1024 + 1);
    const clipboardData = new DataTransfer();
    clipboardData.setData("text/plain", text);
    // Firefox fills a scripted paste only from its own dataType and data.
    const paste = { clipboardData, dataType: "text/plain", data: text, cancelable: true, bubbles: true };
    return input.dispatchEvent(new ClipboardEvent("paste", paste));
  });

  expect(accepted).toBe(false);
  await expect(page.locator("#input-note")).toHaveText(TOO_LONG);
  await expect(page.locator("#input-limit")).toHaveText(CHANGE_INPUT_LIMIT);
  await expect(page.locator("#input-limit")).toBeVisible();
  await expect(page.locator("#input-limit").getByRole("link")).toHaveAttribute("href", LIMITS);
  expect(await page.locator("#input").inputValue()).toBe("");

  await page.locator("#input").fill("<svg/>");
  await expect(page.locator("#input-limit")).toBeHidden();
});

test("a paste under 2 MiB of characters and over 2 MiB of bytes is refused", async ({ page, browserName }) => {
  test.skip(browserName === "webkit", "WebKit does not let a script build a paste event with data");
  await open(page);

  const accepted = await page.locator("#input").evaluate((input) =>
    [1024 * 1024, 1024 * 1024 + 1].map((length) => {
      const text = "é".repeat(length);
      const clipboardData = new DataTransfer();
      clipboardData.setData("text/plain", text);
      const paste = { clipboardData, dataType: "text/plain", data: text, cancelable: true, bubbles: true };
      return input.dispatchEvent(new ClipboardEvent("paste", paste));
    }),
  );

  expect(accepted).toEqual([true, false]);
  await expect(page.locator("#input-note")).toHaveText(TOO_LONG);
});

test("an input over 2 MiB of bytes is not run, whatever its length in characters", async ({ page }) => {
  await open(page);

  await page.locator("#input").fill("<svg>" + "猫".repeat(700_000));

  await expect(page.locator("#status")).toHaveText(TOO_LONG);
  await expect(page.locator("#result")).toBeHidden();
});

test("a refusal by a default limit says that the limit can be changed", async ({ page }) => {
  const seen = await open(page);
  const note = page.locator("#default-limit");
  await expect(note).toBeHidden();

  await pick(page, "Reference bomb");
  await expect(page.locator("#status")).toHaveText(/^Refused: svgsanitize: document is over a limit/);
  await expect(note).toBeVisible();
  await expect(note).toHaveText(CHANGE_DEFAULT_LIMIT);
  await expect(note.getByRole("link")).toHaveAttribute("href", LIMITS);

  await pick(page, "Entity bomb");
  await expect(page.locator("#status")).toHaveText(/declares entities$/);
  await expect(note).toBeHidden();

  await pick(page, "Reference bomb");
  await expect(note).toBeVisible();
  await pick(page, "Script and onload");
  await expect(page.locator("#status")).toHaveText(/^Sanitized\./);
  await expect(note).toBeHidden();
  await nothingRan(page, seen);
});

test("a reference cycle is not said to depend on a setting", async ({ page }) => {
  await open(page);

  await page.locator("#input").fill('<svg xmlns="http://www.w3.org/2000/svg"><g id="a"><use href="#a"/></g></svg>');

  await expect(page.locator("#status")).toHaveText(/an element refers to itself$/);
  await expect(page.locator("#default-limit")).toBeHidden();
});

test("an input over the page's limit says that the library takes more", async ({ page }) => {
  await open(page);
  const note = page.locator("#page-limit");

  await page.locator("#input").evaluate((input) => {
    input.value = "a".repeat(2 * 1024 * 1024 + 1);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
  await expect(page.locator("#status")).toHaveText(TOO_LONG);
  await expect(note).toHaveText(CHANGE_INPUT_LIMIT);
  await expect(note).toBeVisible();
  await expect(note.getByRole("link")).toHaveAttribute("href", LIMITS);
  await expect(page.locator("#default-limit")).toBeHidden();

  await page.locator("#input").fill("");
  await expect(page.locator("#status")).toHaveText(EMPTY);
  await expect(note).toBeHidden();
});

test("the limit note fits a phone", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 800 });
  await open(page);

  await pick(page, "Reference bomb");
  await expect(page.locator("#default-limit")).toBeVisible();

  const spill = () => document.documentElement.scrollWidth - document.documentElement.clientWidth;
  expect(await page.evaluate(spill)).toBeLessThanOrEqual(0);
  await page.locator("#status").scrollIntoViewIfNeeded();
  await page.screenshot({ path: test.info().outputPath("limit-note-375.png") });
});

test("a megabyte in one word is sanitized and shown", async ({ page }) => {
  await open(page);
  const word = "a".repeat(1_000_000);

  await page.locator("#input").fill(`<svg xmlns="http://www.w3.org/2000/svg"><text>${word}</text></svg>`);

  await expect(page.locator("#status")).toHaveText("Sanitized. Nothing was left out.");
  expect(await page.locator("#output").evaluate((output) => output.textContent.length)).toBe(1_000_059);
  await page.getByLabel("AllowRasterImages").check();
  await expect(page.getByLabel("AllowRasterImages")).toBeChecked();
});

test("the box holds at most 2 MiB, and the library refuses what is over its own limit", async ({ page }) => {
  await open(page);

  await page.locator("#input").fill("<svg>" + "a".repeat(2 * 1024 * 1024));

  expect(await page.locator("#input").evaluate((input) => input.value.length)).toBe(2 * 1024 * 1024);
  await expect(page.locator("#status")).toHaveText(
    "Refused: svgsanitize: input is larger than the limit of 1048576 bytes",
  );
  await expect(page.locator("#result")).toBeHidden();
});

test("an input over 2 MiB put in the box by a script is not run", async ({ page }) => {
  await open(page);
  await pick(page, "Script and onload");
  await expect(page.locator("#result")).toBeVisible();

  await page.locator("#input").evaluate((input) => {
    input.value = "<svg>" + "a".repeat(2 * 1024 * 1024);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });

  await expect(page.locator("#status")).toHaveText(TOO_LONG);
  await expect(page.locator("#result")).toBeHidden();
});

test("a run that does not answer is stopped after 5 seconds and the page recovers", async ({ page }) => {
  await page.route("**/worker.js*", (route) =>
    route.fulfill({
      contentType: "text/javascript",
      body: 'self.postMessage({ type: "ready", version: "stub" });',
    }),
  );
  await open(page);
  await page.unroute("**/worker.js*");

  await page.locator("#input").fill('<svg xmlns="http://www.w3.org/2000/svg"/>');
  await expect(page.locator("#status")).toHaveText("Stopped after 5 seconds. The sanitizer was restarted.", {
    timeout: 10_000,
  });
  await expect(page.locator("#result")).toBeHidden();

  await page.locator("#input").fill('<svg xmlns="http://www.w3.org/2000/svg"><circle r="1"/></svg>');
  await expect(page.locator("#status")).toHaveText("Sanitized. Nothing was left out.");
});

test("a sanitizer that does not load shows an error and a way to try again", async ({ page }) => {
  await page.route("**/svgsanitize.wasm*", (route) => route.fulfill({ status: 404, body: "" }));
  await page.goto("./");

  await expect(page.locator("#status")).toHaveText("The sanitizer did not load: the sanitizer answered 404.");
  await expect(page.getByRole("button", { name: "Try again" })).toBeVisible();

  await page.unroute("**/svgsanitize.wasm*");
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.locator("#status")).toHaveText(EMPTY);
  await expect(page.getByRole("button", { name: "Try again" })).toBeHidden();
});

test("the policy of the page stops an inline script and an outside image", async ({ page }) => {
  await page.goto("./");
  await expect(page.locator("#status")).toHaveText(EMPTY);

  const policy = await page.locator('meta[http-equiv="Content-Security-Policy"]').getAttribute("content");
  expect(policy).toContain("default-src 'none'");
  expect(policy).toContain("'wasm-unsafe-eval'");
  expect(policy).not.toContain("'unsafe-inline'");
  expect(policy).not.toContain("'unsafe-eval'");

  const blocked = await page.evaluate(
    () =>
      new Promise((resolve) => {
        const directives = [];
        document.addEventListener("securitypolicyviolation", (event) => {
          directives.push(event.effectiveDirective);
          if (directives.length === 2) {
            resolve(directives.sort());
          }
        });
        const script = document.createElement("script");
        script.textContent = "window.inline = true";
        document.head.append(script);
        const image = new Image();
        image.src = "https://attacker.example/pixel.png";
        document.body.append(image);
        setTimeout(() => resolve(directives.sort()), 3000);
      }),
  );
  expect(blocked).toEqual(["img-src", "script-src-elem"]);
  expect(await page.evaluate(() => window.inline)).toBeUndefined();
});

test("an example opened on its own is text, not a drawing", async ({ page }) => {
  const seen = watch(page);

  const response = await page.goto("./examples/script.svg.txt");

  expect(response.headers()["content-type"]).toMatch(/^text\/plain/);
  await page.waitForTimeout(250);
  expect(await page.evaluate(() => window.pwned)).toBeUndefined();
  expect(seen.outside).toEqual([]);
});

for (const scheme of ["light", "dark"]) {
  test(`meets WCAG 2.2 AA when empty and with a result, in ${scheme} mode`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: scheme });
    await open(page);
    const tags = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"];

    expect((await new AxeBuilder({ page }).withTags(tags).analyze()).violations).toEqual([]);

    await pick(page, "Script and onload");
    await expect(page.locator("#status")).toHaveText(/^Sanitized\./);
    expect((await new AxeBuilder({ page }).withTags(tags).analyze()).violations).toEqual([]);

    await pick(page, "Reference bomb");
    await expect(page.locator("#default-limit")).toBeVisible();
    expect((await new AxeBuilder({ page }).withTags(tags).analyze()).violations).toEqual([]);
  });
}

for (const scheme of ["light", "dark"]) {
  for (const width of [375, 768, 1280]) {
    test(`nothing spills sideways at ${width} pixels in ${scheme} mode`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: scheme });
      await page.setViewportSize({ width, height: 800 });
      await open(page);

      await pick(page, "A clean banner");
      await expect(page.locator("#status")).toHaveText(/^Sanitized\./);
      await pick(page, "Outside requests");
      await expect(page.locator("#rows tr").first()).toBeVisible();

      const spill = await page.evaluate(
        () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
      );
      await page.screenshot({ fullPage: true, path: test.info().outputPath(`page-${scheme}-${width}.png`) });
      const headingHeights = await page
        .locator("#report th")
        .evaluateAll((headings) => headings.map((heading) => heading.getBoundingClientRect().height));
      const oneLine = await page.locator("#summary").evaluate((line) => line.getBoundingClientRect().height);
      expect(Math.max(...headingHeights)).toBeLessThan(2 * oneLine);
      expect(spill).toBeLessThanOrEqual(0);
    });
  }
}

test("the keyboard reaches every control, in order, with a visible focus", async ({ page, browserName }) => {
  test.skip(browserName === "webkit", "WebKit skips buttons on Tab unless the system setting is on");
  await open(page);
  await pick(page, "Script and onload");
  await expect(page.locator("#status")).toHaveText(/^Sanitized\./);
  await page.locator("header a").nth(1).focus();
  await page.keyboard.press("Shift+Tab");

  const stops = [];
  for (let i = 0; i < 18; i++) {
    if (i > 0) {
      await page.keyboard.press("Tab");
    }
    stops.push(
      await page.evaluate(() => {
        const focused = document.activeElement;
        const outline = getComputedStyle(focused).outlineStyle;
        return (focused.id || focused.textContent.trim()) + (outline === "none" ? " (no outline)" : "");
      }),
    );
  }

  expect(stops).toEqual([
    "svgsanitize",
    "by friendeyes",
    "reference",
    "GitHub",
    "Script and onload",
    "Handlers and javascript: links",
    "HTML in foreignObject",
    "Outside requests",
    "Entity bomb",
    "Reference bomb",
    "Copied from HTML",
    "Embedded images",
    "A clean banner",
    "input",
    "allow-raster-images",
    "accept-missing-namespace",
    "output",
    "report",
  ]);

  await page.locator("#accept-missing-namespace").focus();
  await page.keyboard.press("Space");
  await expect(page.getByLabel("AcceptMissingNamespace")).toBeChecked();
});
