package lint

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const cloudflareConfigScript = `
import { existsSync } from "node:fs";
const load = async (f) => {
	if (!existsSync(f)) return {};
	let c = (await import(process.cwd() + "/" + f)).default;
	if (typeof c === "function") c = c({ mode: undefined, isPreview: false });
	return (await c) ?? {};
};
const w = (await load("cloudflare.config.ts")).worker ?? {};
const b = await load("wrangler.config.ts");
const env = Object.entries(w.env ?? {});
const assets = env.find(([, v]) => v?.type === "assets");
console.log(JSON.stringify({
	name: w.name,
	main: typeof w.entrypoint === "string" ? w.entrypoint : undefined,
	compatibility_date: w.compatibilityDate,
	workers_dev: w.workersDev,
	vars: Object.fromEntries(env.filter(([, v]) => v?.type === "text").map(([k, v]) => [k, String(v.value)])),
	observability: w.observability && { enabled: w.observability.enabled },
	placement: w.placement?.mode && { mode: w.placement.mode },
	assets: (assets || w.assets || b.assetsDirectory) && {
		directory: b.assetsDirectory,
		binding: assets?.[0],
		not_found_handling: w.assets?.notFoundHandling,
		html_handling: w.assets?.htmlHandling,
		run_worker_first: w.assets?.runWorkerFirst,
	},
	ratelimits: env.filter(([, v]) => v?.type === "ratelimit").map(([k]) => ({ name: k })),
	routes: [
		...(w.domains ?? []).map((pattern) => ({ pattern, custom_domain: true })),
		...[w.triggers ?? []].flat().filter((t) => t?.type === "fetch" && typeof t.pattern === "string")
			.map((t) => ({ pattern: t.pattern, zone_name: t.zone })),
	],
}));
`

func isCloudflareConfig(w WranglerConfig) bool {
	return strings.HasSuffix(w.RelPath, ".ts")
}

func parseCloudflareConfig(rel, abs string) WranglerConfig {
	cmd := exec.Command("node", "--input-type=module", "--disable-warning=ExperimentalWarning", "-e", cloudflareConfigScript)
	cmd.Dir = filepath.Dir(abs)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		cfg := parseWranglerJSONC(rel, abs, []byte("{}"))
		cfg.ParseErr = fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
		return cfg
	}
	cfg := parseWranglerJSONC(rel, abs, out)
	if src, err := os.ReadFile(abs); err == nil {
		cfg.Raw = string(src)
	}
	return cfg
}
