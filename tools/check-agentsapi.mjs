#!/usr/bin/env node

import { operations } from "../demo/content/education.mjs";

import { checkContract } from "../reai/client/contract.mjs";
import { checkClient } from "./client-docs.mjs";

const document = await checkContract();
await checkClient(document);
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
