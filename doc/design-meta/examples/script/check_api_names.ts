import { basename } from "node:path";
import type { CheckResult, ScriptRequest, ScriptResponse } from "../script-protocol";

const request: ScriptRequest = await Bun.stdin.json();
const checks = request.files.map((file): CheckResult => {
  const test = `lowercase-api-name:${file}`;
  const name = basename(file);
  if (name === name.toLowerCase()) return { test, action: "pass" };
  return {
    test,
    action: "fail",
    message: "Use a lowercase API filename.",
    location: { file },
  };
});
const response: ScriptResponse = { checks };
console.log(JSON.stringify(response));
