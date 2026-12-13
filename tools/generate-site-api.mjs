#!/usr/bin/env node

import { mkdir, writeFile } from "node:fs/promises";
import { dirname } from "node:path";
import { fileURLToPath } from "node:url";

import {
  documentUrl,
  generateSiteApiTypes,
  generatedTypesUrl,
  readSiteCatalog,
} from "../reai/client/contract.mjs";

import { writeClient } from "./client-docs.mjs";

const catalog = await readSiteCatalog();
const generatedTypes = await generateSiteApiTypes(catalog);
await writeClient(catalog);
await mkdir(dirname(fileURLToPath(generatedTypesUrl)), { recursive: true });
await writeFile(generatedTypesUrl, generatedTypes);
console.log(`Generated ReAI Site API declarations from ${documentUrl}.`);
