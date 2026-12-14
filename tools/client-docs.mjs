import { readFile, writeFile } from "node:fs/promises";
import { ReaiSiteClient } from "../reai/client/index.mjs";
import { escapeComment, guidance } from "../reai/client/contract.mjs";

const clientUrl = new URL("../reai/client/index.mjs", import.meta.url);

// Exercise the actual wrappers with placeholders. No network, credentials or second route map.
async function requestFor(name, parameters) {
  const client = new ReaiSiteClient({
    token: "contract-test",
    baseUrl: "https://site.invalid",
    fetch: async (url, init) => new Request(url, init),
  });
  const values = {
    context: { market: "test", locale: "en" }, body: {}, review: {},
    variantIds: ["test"], page: { cursor: "opaque", pageSize: 5 },
  };
  const args = parameters.map(key => values[key] ?? "{" + key + "}");
  const { response } = await client[name](...args);
  return response;
}

function jsonType(schema) {
  if (schema.type === "array") return jsonType(schema.items) + "[]";
  if (!/^#\/schemas\/[A-Za-z_$][\w$]*$/.test(schema.$ref)) throw new Error("Unsupported client schema " + JSON.stringify(schema));
  return 'SiteSchemas["' + schema.$ref.slice("#/schemas/".length) + '"]';
}

function methodDocs(card, tags, request) {
  const url = new URL(request.url);
  for (const [name, input] of Object.entries(card.inputs?.header ?? {})) {
    if (input.required && !request.headers.has(name)) throw new Error("Missing header " + name);
  }
  for (const [name, input] of Object.entries(card.inputs?.query ?? {})) {
    if (input.required && !url.searchParams.has(name)) throw new Error("Missing query parameter " + name);
  }
  for (const name of url.searchParams.keys()) {
    if (!Object.hasOwn(card.inputs?.query ?? {}, name)) throw new Error("Undocumented query parameter " + name + " on " + card.path);
  }
  const lines = [card.title ?? card.path, card.method + " " + card.path, ...guidance(card)];
  if (card.description) lines.push(card.description);
  if (card.body) {
    const schema = card.body.content["application/json"].schema;
    if (!request.body || !tags.some(tag => / (body|review)$/.test(tag))) throw new Error("Missing body for " + card.path);
    tags = tags.map(tag => tag.replace(/^@param .* (body|review)$/, "@param {" + jsonType(schema) + "} $1"));
  }
  const successes = Object.entries(card.returns).filter(([code]) => code.startsWith("2"));
  if (successes.length !== 1) throw new Error("Expected one success response for " + card.path);
  const [status, {content}] = successes[0];
  let result = "void";
  if (content?.["application/json"]) {
    result = jsonType(content["application/json"].schema);
    if (card.returns["304"]) lines.push("On 304, use the cached representation instead of calling json().");
  } else if (content?.["application/pdf"]) {
    if (request.headers.get("accept") !== "application/pdf") throw new Error("Expected PDF Accept header");
    lines.push("Read PDF bytes with response.arrayBuffer().");
    result = "never";
  } else if (!content) {
    lines.push("HTTP " + status + " has no response body. Check response.status without calling json().");
  } else throw new Error("Unsupported success response for " + card.path);
  const prose = lines.map(line => escapeComment(line).replaceAll("@", "&#64;"));
  const docs = [...prose, ...tags, "@returns {Promise<SiteApiResponse<" + result + ">>}"];
  return "  /**\n" + docs.map(line => "   * " + line).join("\n") + "\n   */";
}

export async function generateClientDocs(catalog, source) {
  const routes = new Map(Object.values(catalog.operations).map(card => [card.method + " " + card.path, card]));
  const covered = new Set(), documented = new Set();
  // Only replace method JSDoc. Keep handwritten parameter tags for SDK-only calling conventions.
  const pattern = /^  \/\*\*((?:(?!\*\/)[\s\S])*)\*\/(?=\n  (?:async )?(\w+)\(([^)]*)\) \{)/gm;
  pattern.lastIndex = source.indexOf("export class ReaiSiteClient");
  let output = "", cursor = 0;
  for (const match of source.matchAll(pattern)) {
    const [comment, doc, name, params] = match;
    // The hosted discount form is outside the authenticated Site API.
    if (name === "constructor" || name === "applyHostedCheckoutDiscount") continue;
    const keys = params ? params.split(",").map(param => param.trim().split(" ")[0]) : [];
    const request = await requestFor(name, keys);
    const key = request.method + " " + decodeURIComponent(new URL(request.url).pathname);
    const card = routes.get(key);
    if (!card) throw new Error("No Site operation for " + name + " (" + key + ")");
    const tags = doc.match(/@param [^@\n]+/g)?.map(tag => tag.trim()) ?? [];
    if (tags.length !== keys.length) throw new Error("Check parameter annotations for " + name);
    output += source.slice(cursor, match.index) + methodDocs(card, tags, request);
    cursor = match.index + comment.length;
    covered.add(key);
    documented.add(name);
  }
  for (const name of Object.getOwnPropertyNames(ReaiSiteClient.prototype)) {
    if (!["constructor", "applyHostedCheckoutDiscount"].includes(name) && !documented.has(name)) {
      throw new Error("Missing SDK method documentation for " + name);
    }
  }
  for (const key of routes.keys()) if (!covered.has(key)) throw new Error("Missing SDK method for " + key);
  return output + source.slice(cursor);
}

export async function checkClient(catalog) {
  const source = await readFile(clientUrl, "utf8");
  if (source !== await generateClientDocs(catalog, source)) throw new Error("Stale SDK method docs. Run npm run generate:site-api");
}

export async function writeClient(catalog) {
  await writeFile(clientUrl, await generateClientDocs(catalog, await readFile(clientUrl, "utf8")));
}
