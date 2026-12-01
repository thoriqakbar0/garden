# Upstream compatibility baseline

Source: `https://github.com/vercel/eve`

Official runtime source commit: `e07d99030136003f2cf3d6daa3f86ae8db5a60dd`

Official runtime package: `eve@1.6.0`

Native HTTP baseline: Eve `0.27.6` at `05f348023d4268c974c225c1189a283ace20b742`.

Behavioral fixtures ported into native Go tests:

- `e2e/fixtures/agent-workflow-stress/evals/sequential-workflow-turns.eval.ts`
- `e2e/fixtures/agent-workflow-stress/evals/concurrent-workflow-turns.eval.ts`
- `e2e/fixtures/agent-schedules/evals/stream-resume.eval.ts`
- `e2e/fixtures/agent-schedules/evals/schedule-dispatch.eval.ts`
- `e2e/fixtures/agent-cancellation/evals/cancel-turn.eval.ts`

The Go tests assert the observable behavior rather than copying TypeScript
implementation details.

The shared client lives in `internal/contracttest/client.go`. Garden runs it in
`internal/server/server_test.go`; the environment-gated Eve `0.27.6` targets live
in `internal/contracttest/official_test.go`:

- `EVE_OFFICIAL_BASE_URL` targets the official conversation fixture.
- `EVE_OFFICIAL_CANCELLATION_BASE_URL` targets the official cancellation fixture.

A skipped official target is not differential evidence.

## Credential-free official acceptance

`examples/eve-parity` pins the npm package and uses Eve's authored `mockModel`
plus `just-bash` sandbox. `make test-official` installs its lockfile and runs
`TestOfficialEveAuthoredTypeScriptAndSandboxTerminal` without model-provider
credentials. The test is not skipped in that target and proves the authored
TypeScript tool, sandbox command, model feedback loop, and v27 turn completion.

The external conversation and cancellation URLs above remain separate
differential targets; they are not implied by the parity fixture.
