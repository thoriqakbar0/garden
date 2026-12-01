import { defineTool } from "eve/tools";
import { bash } from "eve/tools/bash";
import { never } from "eve/tools/approval";

export default defineTool({
  ...bash,
  approval: never(),
});
