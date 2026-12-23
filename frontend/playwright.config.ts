import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "./e2e",
  timeout: 90000,
  workers: 1,
  use: {
    baseURL: process.env.BASE_URL || "http://localhost:8088",
    channel: process.env.CHANNEL,
    viewport: { width: 1440, height: 900 },
    screenshot: "only-on-failure",
  },
});
