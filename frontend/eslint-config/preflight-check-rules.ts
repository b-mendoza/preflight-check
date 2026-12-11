import { defineConfig } from "eslint/config";

import preflightCheck from "../eslint-plugin-preflight-check/index.ts";
import { PLUGIN_NAMES, SEVERITY_LEVELS } from "./constants.ts";

export const preflightCheckRules = defineConfig({
  // @ts-expect-error TS2322: The @typescript-eslint/utils rule context has members that the ESLint 10 rule context lacks, such as parserOptions and getAncestors.
  plugins: {
    [PLUGIN_NAMES.PreflightCheck]: preflightCheck,
  },
  rules: {
    [`${PLUGIN_NAMES.PreflightCheck}/no-late-request-body-read`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/no-module-scope-http-client`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/no-query-client-props`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/no-silent-test-prerequisite`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/prefetch-route-data-without-waiting`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/require-backend-request-signal`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/require-colocated-test`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/require-ky-json-schema`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/require-relative-backend-path`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/require-strict-msw-server`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/use-effect-in-custom-hook`]:
      SEVERITY_LEVELS.Error,
    [`${PLUGIN_NAMES.PreflightCheck}/use-shared-render-helper`]:
      SEVERITY_LEVELS.Error,
  },
});
