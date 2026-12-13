export const documentUrl = process.env.REAI_SITE_AGENTSAPI_URL || "https://app.reai.no/agentsapi/site/catalog";
export const generatedTypesUrl = new URL("../reai/client/site-api.d.ts", import.meta.url);

const generatedHeader = `/**
 * This file was generated from the ReAI Site AgentsAPI document.
 * Run npm run generate:site-api instead of editing it.
 */

`;
const methods = ["get", "put", "post", "delete", "options", "head", "patch", "trace"];
const parameterLocations = ["query", "header", "path", "cookie"];
const emptyComponents = ["responses", "parameters", "requestBodies", "headers", "pathItems"];

export async function readSiteCatalog() {
  const response = await fetch(documentUrl, { headers: { Accept: "application/json" } });
  if (!response.ok) throw new Error(`Could not read ${documentUrl}: HTTP ${response.status}`);
  const catalog = await response.json();
  if (catalog.agentsapi !== 1 || !catalog.operations || !catalog.schemas) {
    throw new Error("Expected a complete Site AgentsAPI 1 catalog");
  }
  return catalog;
}

// Preserve the client type surface while consuming the native operation cards.
export async function generateSiteApiTypes(document) {
  const paths = {};
  for (const [id, card] of Object.entries(document.operations)) {
    const method = card.method.toLowerCase();
    if (!card.path.startsWith("/site/v1/") || !methods.includes(method)) throw new Error("Unexpected Site route " + id);
    const path = paths[card.path] ??= {};
    if (path[method]) throw new Error("Duplicate Site route " + id);
    const responses = { ...card.returns };
    for (const code of card.sharedResponses ?? []) {
      const shared = document.responses[code];
      if (!shared) throw new Error("Missing shared response " + code);
      responses[code] = shared;
    }
    path[method] = { ...card, id, responses };
  }
  const ordered = Object.fromEntries(Object.keys(paths).sort().map((key) => [key, paths[key]]));
  const operations = Object.values(ordered).flatMap((item) => methods.map((method) => item[method]).filter(Boolean));
  const components = [
    `schemas: ${entries(document.schemas, schemaType)};`,
    ...emptyComponents.map((name) => `${name}: never;`),
  ];
  return `${generatedHeader}${[
    `export interface paths ${entries(ordered, pathItemType, JSON.stringify)}`,
    "export type webhooks = Record<string, never>;",
    `export interface components ${block(components)}`,
    "export type $defs = Record<string, never>;",
    `export interface operations ${block(operations.map((operation) => `${operation.id}: ${operationType(operation)};`))}`,
  ].join("\n")}\n`;
}

function pathItemType(item) {
  return block([
    `parameters: ${parametersType({})};`,
    ...methods.map((method) => {
      const operation = item[method];
      if (!operation) return `${method}?: never;`;
      const doc = comment({ title: operation.title, description: operation.description });
      return `${doc}${method}: operations[${JSON.stringify(operation.id)}];`;
    }),
  ]);
}

function operationType(operation) {
  const body = operation.body;
  return block([
    `parameters: ${parametersType(operation.inputs ?? {})};`,
    body ? `requestBody${body.required ? "" : "?"}: ${block([`content: ${contentType(body.content)};`])};` : "requestBody?: never;",
    `responses: ${entries(operation.responses, responseType)};`,
  ]);
}

function parametersType(parameters) {
  return block(parameterLocations.map((location) => {
    const matching = Object.entries(parameters[location] ?? {}).map(([name, input]) => ({ name, ...input }));
    if (!matching.length) return `${location}?: never;`;
    const members = matching.map((parameter) => member(parameter.name, parameter, parameter.required, schemaType(parameter.schema)));
    return `${location}${matching.some((parameter) => parameter.required) ? "" : "?"}: ${block(members)};`;
  }));
}

function responseType(response) {
  return block([
    `headers: ${block(["[name: string]: unknown;"])};`,
    response.content ? `content: ${contentType(response.content)};` : "content?: never;",
  ]);
}

function contentType(content) {
  return entries(content, (media) => schemaType(media.schema), JSON.stringify);
}

function schemaType(schema) {
  if (!schema) return "unknown";
  if (schema.$ref) return `components["schemas"][${JSON.stringify(schema.$ref.replace("#/schemas/", ""))}]`;
  if (schema.anyOf) return schema.anyOf.map(schemaType).join(" | ");
  const types = [schema.type].flat();
  const type = types.find((candidate) => candidate !== "null");
  const nullable = types.includes("null");
  if (!type && nullable) return "null";
  const result = nonNullType(schema, type);
  return nullable ? `${result} | null` : result;
}

function nonNullType(schema, type) {
  if (schema.enum) return schema.enum.filter((value) => value !== null).map((value) => JSON.stringify(value)).join(" | ");
  if (type === "string" || type === "boolean") return type;
  if (type === "number" || type === "integer") return "number";
  if (type === "array") {
    const itemType = schemaType(schema.items);
    return /[ |]/.test(itemType) ? `(${itemType})[]` : `${itemType}[]`;
  }
  if (type === "object" || schema.properties) {
    const required = new Set(schema.required || []);
    const members = Object.entries(schema.properties || {})
      .map(([name, property]) => member(name, property, required.has(name), schemaType(property)));
    return members.length ? block(members) : "Record<string, never>";
  }
  throw new Error(`Unsupported Site API schema: ${JSON.stringify(schema)}`);
}

function entries(object = {}, type, name = propertyName) {
  return block(Object.entries(object).map(([key, value]) => `${comment(value)}${name(key)}: ${type(value)};`));
}

function member(name, node, required, type) {
  return `${comment(node)}${propertyName(name)}${required ? "" : "?"}: ${type};`;
}

function comment(node) {
  const lines = [];
  if (node.title) lines.push(node.title);
  if (node.format) lines.push(`Format: ${node.format}`);
  if (node.description) lines.push(`@description ${node.description}`);
  if (node.enum) lines.push(`@enum {${[node.type].flat().find((type) => type !== "null")}}`);
  if (node.example !== undefined) lines.push(`@example ${typeof node.example === "string" ? node.example : JSON.stringify(node.example)}`);
  if (lines.length <= 1) return lines.length ? `/** ${lines[0]} */\n` : "";
  return `/**\n${lines.map((line) => ` * ${line}`).join("\n")}\n */\n`;
}

function block(members) {
  return `{\n${members.join("\n").replace(/^/gm, "    ")}\n}`;
}

function propertyName(name) {
  return /^[A-Za-z_$][\w$]*$|^\d+$/.test(name) ? name : JSON.stringify(name);
}
