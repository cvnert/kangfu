import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import { router } from "./router";
import { useAuth } from "./core/auth";
import { useTeacher, useStudent } from "./core/data";
import "./style.css";
const app = createApp(App);
app.use(createPinia());
app.use(router);
window.addEventListener("session-expired", () => {
  useAuth().clear();
  useTeacher().reset();
  useStudent().reset();
  void router.replace({ path: "/login", query: { expired: "1" } });
});
app.mount("#app");
