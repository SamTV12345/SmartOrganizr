import { defineConfig, devices } from "@playwright/test";

// Runs the UI against the real Go backend and a real MySQL. The mocked specs in
// e2e/ check details fast; these check that UI and API actually fit together.
// Needs MySQL on port 3307, see docs/testing.md; the backend is started from here.
const BASE_URL = "https://localhost:5173";

export default defineConfig({
    testDir: "./e2e-full",
    fullyParallel: false,
    workers: 1,
    forbidOnly: !!process.env.CI,
    reporter: [["list"]],
    timeout: 60_000,
    use: { baseURL: BASE_URL, ignoreHTTPSErrors: true, locale: "de-DE", trace: "retain-on-failure" },
    projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
    webServer: [
        {
            command: "./start.sh",
            cwd: "./e2e-full/backend",
            url: "http://localhost:8080/health",
            reuseExistingServer: !process.env.CI,
            timeout: 300_000,
        },
        {
            command: "pnpm dev",
            url: BASE_URL + "/ui/",
            ignoreHTTPSErrors: true,
            reuseExistingServer: !process.env.CI,
            timeout: 120_000,
        },
    ],
});
