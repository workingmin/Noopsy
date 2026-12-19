import "@noopsy/ui/tokens.css";
import { createApp } from "vue";
import { initBranding } from "@noopsy/config";
import App from "./App.vue";
import "./style.css";

void initBranding().then(() => {
  createApp(App).mount("#app");
});
