import { defineConfig } from "eslint/config";
import globals from "globals";

import { PLUGIN_NAMES, SEVERITY_LEVELS } from "./constants.ts";

export const toolingRules = defineConfig(
  {
    files: ["**/playwright.config.ts"],
    rules: {
      [`${PLUGIN_NAMES.PreflightCheck}/no-playwright-web-server`]:
        SEVERITY_LEVELS.Error,
    },
  },
  {
    files: ["eslint-plugin-preflight-check/rules/*.ts"],
    rules: {
      [`${PLUGIN_NAMES.PreflightCheck}/require-rule-contract`]:
        SEVERITY_LEVELS.Error,
    },
  },
  {
    files: ["**/*.{js,jsx,ts,tsx,mjs,cjs,mts,cts}"],
    ignores: ["src/**"],
    rules: {
      [`${PLUGIN_NAMES.PreflightCheck}/no-cwd-relative-recursive-rm`]:
        SEVERITY_LEVELS.Error,
    },
  },
  {
    files: [
      "e2e/**/*.ts",
      "playwright.config.ts",
      "eslint.config.ts",
      "eslint-config/**/*.ts",
      "scripts/**/*.ts",
      "vite.config.ts",
      "vitest.config.ts",
      "eslint-plugin-preflight-check/**/*.ts",
    ],
    languageOptions: {
      globals: globals.node,
    },
  },
  {
    files: ["e2e/**"],
    rules: {
      [`${PLUGIN_NAMES.PreflightCheck}/no-e2e-network-mock`]:
        SEVERITY_LEVELS.Error,
      [`${PLUGIN_NAMES.PreflightCheck}/no-playwright-elapsed-wait`]:
        SEVERITY_LEVELS.Error,
    },
  },
);
