import assert from "node:assert/strict";
import test from "node:test";
import {
  dispatchWorkerMessage,
  markdownLinesToBlocks,
  parseMarkdownUnits,
  stripMarkdownInline,
} from "./worker.js";

function runLocalImport(filename, content, extension) {
  return new Promise((resolve, reject) => {
    const importId = "imp-1";
    const docs = [];
    const postFn = (msg) => {
      if (msg.type === "emitDocument") {
        docs.push(msg.document);
        queueMicrotask(() => {
          dispatchWorkerMessage({ type: "emitAck", importId, unitId: msg.document.unitId }, postFn);
        });
      } else if (msg.type === "parseComplete") {
        resolve({ docs, catalogTree: msg.catalogTree });
      } else if (msg.type === "parseError") {
        reject(new Error(`${msg.code}: ${msg.message}`));
      }
    };

    dispatchWorkerMessage(
      {
        type: "parseLocalFile",
        importId,
        extension,
        file: {
          name: filename,
          text: async () => content,
        },
        metadata: { language: "en" },
      },
      postFn,
    );
  });
}

test("stripMarkdownInline strips formatting while keeping readable text and prosigns", () => {
  assert.equal(
    stripMarkdownInline("Read **bold** and *italic* with `code` plus my_snake_case and _em_."),
    "Read bold and italic with code plus my_snake_case and em.",
  );
  assert.equal(
    stripMarkdownInline("Visit [LongMorse](https://example.com) and ![diagram](img.png) <AR>."),
    "Visit LongMorse and diagram <AR>.",
  );
  assert.equal(stripMarkdownInline("Escaped \\*star\\* and ~~old~~"), "Escaped *star* and old");
});

test("parseMarkdownUnits converts single/no-H1 markdown into a single unit with headings and lists", () => {
  const md = [
    "# Intro Title",
    "",
    "Paragraph with **bold** [link](https://x.test) and <BT>.",
    "",
    "## Subheading",
    "",
    "- First item",
    "- Second item",
    "",
    "> Quoted line here.",
    "",
    "---",
    "",
    "```sh",
    "# Not a chapter heading",
    "echo hi",
    "```",
  ].join("\n");

  const docs = parseMarkdownUnits(md, "notes", "local:1", "en");
  assert.equal(docs.length, 1);
  assert.equal(docs[0].unitId, "local:1/part-1");
  assert.equal(docs[0].blocks[0].kind, "heading");
  assert.equal(docs[0].blocks[0].headingLevel, 1);

  const flatText = (b) => b.runs.map((r) => r.display ?? r.text).join("");
  assert.equal(flatText(docs[0].blocks[1]), "Paragraph with bold link and <BT>.");
  assert.equal(docs[0].blocks[1].runs.some((r) => r.kind === "prosign" && r.prosign === "BT"), true);
  assert.equal(docs[0].blocks[2].kind, "heading");
  assert.equal(docs[0].blocks[2].headingLevel, 2);
  assert.equal(flatText(docs[0].blocks[3]), "First item");
  assert.equal(flatText(docs[0].blocks[4]), "Second item");
  assert.equal(flatText(docs[0].blocks[5]), "Quoted line here.");
  assert.equal(docs[0].blocks[6].kind, "divider");
  assert.equal(flatText(docs[0].blocks[7]), "# Not a chapter heading");
});

test("parseMarkdownUnits splits multiple H1 headings into navigation chapters and ignores fenced #", async () => {
  const md = [
    "Preface line before chapters.",
    "",
    "# Chapter **One**",
    "",
    "Alpha bravo.",
    "",
    "```bash",
    "# Ignored comment",
    "```",
    "",
    "# Chapter Two",
    "",
    "Charlie delta.",
  ].join("\n");

  const { docs, catalogTree } = await runLocalImport("book.md", md, ".md");
  assert.equal(docs.length, 3);
  assert.equal(catalogTree[0].title, "book");
  assert.deepEqual(
    docs.map((d) => [d.unitId, d.title]),
    [
      ["local:imp-1/ch-1", "book"],
      ["local:imp-1/ch-2", "Chapter One"],
      ["local:imp-1/ch-3", "Chapter Two"],
    ],
  );
  assert.equal(docs[1].blocks.some((b) => b.runs.some((r) => (r.text || "").includes("Ignored comment"))), true);
  assert.equal(docs[2].blocks[0].runs[0].text, "Charlie delta.");
});

test("worker handles .txt normally and rejects unsupported extensions", async () => {
  const { docs, catalogTree } = await runLocalImport("plain.txt", "# Not parsed as MD\n\n**kept**", ".txt");
  assert.equal(catalogTree[0].title, "plain");
  assert.equal(docs.length, 1);
  assert.equal(docs[0].blocks[0].runs[0].text, "# Not parsed as MD");
  assert.equal(docs[0].blocks[1].runs[0].text, "**kept**");

  await assert.rejects(() => runLocalImport("doc.pdf", "x", ".pdf"), /invalid_format/);
  assert.ok(markdownLinesToBlocks(["Plain line"]).length === 1);
});
