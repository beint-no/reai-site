#!/usr/bin/env node

import { operations } from "../demo/content/education.mjs";

import { readFile } from "node:fs/promises";

import {
  documentUrl,
  generateSiteApiTypes,
  generatedTypesUrl,
  readSiteCatalog,
} from "./site-agentsapi.mjs";

const document = await readSiteCatalog();
const requiredPaths = [
  "/site/v1/site",
  "/site/v1/commerce/storefront",
  "/site/v1/commerce/catalog",
  "/site/v1/commerce/products",
  "/site/v1/commerce/products/{handle}",
  "/site/v1/commerce/collections",
  "/site/v1/commerce/collections/{handle}",
  "/site/v1/commerce/availability",
  "/site/v1/commerce/availability/{variantId}",
  "/site/v1/commerce/checkout-sessions",
];

const cards = Object.values(document.operations);
const missingPaths = requiredPaths.filter((path) => !cards.some((card) => card.path === path));
if (missingPaths.length) throw new Error(`Site API AgentsAPI is missing paths: ${missingPaths.join(", ")}`);

const contractOperations = cards.map(({ method, path }) => method + " " + path);
const documentedOperations = operations.map(([, method, path]) => `${method} ${path}`);
if (JSON.stringify([...contractOperations].sort()) !== JSON.stringify([...documentedOperations].sort()))
  throw new Error("Demo educational operation coverage differs from the live Site contract.");

const imageProperties = document.schemas?.ProductImage?.properties || {};
const missingImageProperties = ["url", "alt", "width", "height", "renditions"].filter((name) => !imageProperties[name]);
if (missingImageProperties.length) {
  throw new Error(`ProductImage is missing properties: ${missingImageProperties.join(", ")}`);
}

const expectedTypes = await generateSiteApiTypes(document);
const generatedTypes = await readFile(generatedTypesUrl, "utf8").catch(() => "");
if (generatedTypes !== expectedTypes) {
  throw new Error("Generated Site API declarations are stale; run npm run generate:site-api");
}

console.log(`Validated ${document.title || "Site API"} ${document.version || ""} at ${documentUrl}.`);
