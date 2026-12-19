import "@noopsy/ui/tokens.css";
import "@noopsy/ui/console.css";
import "@noopsy/ui/mobile.css";
import { createApp } from "vue";
import { initBranding } from "@noopsy/config";
import App from "./App.vue";
import { router } from "./router";
import "./style.css";

void initBranding().then(() => {
  createApp(App).use(router).mount("#app");
});
