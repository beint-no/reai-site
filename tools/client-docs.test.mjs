import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";
import { generateSiteApiTypes } from "../reai/client/contract.mjs";
import { generateClientDocs } from "./client-docs.mjs";

const card = {
  title: "Quote */ a cart",
  method: "POST",
  path: "/site/v1/commerce/cart-quote",
  preconditions: ["Published variant"],
  effects: ["No reservation"],
  retry: "Refresh prices",
  outcomes: [{ condition: "Unavailable", action: "Review quantity" }],
  returns: { 200: { description: "OK" } },
  sharedResponses: ["409"],
};
const catalog = { operations: { quote: card }, responses: { 409: { description: "Conflict" } }, schemas: {} };

test("declarations include reviewed guidance, escape comments and resolve shared responses", async () => {
  const types = await generateSiteApiTypes(catalog);
  for (const text of ["Quote *&#47; a cart", "Published variant", "No reservation", "Refresh prices", "Unavailable → Review quantity", "409:", "Conflict"]) {
    assert.ok(types.includes(text), text);
  }
  await assert.rejects(generateSiteApiTypes({ ...catalog, responses: {} }), /Missing shared response/);
  await assert.rejects(generateSiteApiTypes({ ...catalog, operations: { a: card, b: card } }), /Duplicate Site route/);
});

test("SDK contract rejects drift in a real wrapper without sending HTTP", async () => {
  const source = await readFile(new URL("../reai/client/index.mjs", import.meta.url), "utf8");
  const site = { method: "GET", path: "/site/v1/site", returns: card.returns };
  await assert.rejects(generateClientDocs({ operations: {} }, source), /No Site operation for site /);
  const inputs = { header: { "Required-Header": { required: true } } };
  await assert.rejects(generateClientDocs({ operations: { site: { ...site, inputs } } }, source), /Missing header Required-Header/);
});
