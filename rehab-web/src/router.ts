import { createRouter, createWebHistory } from "vue-router";
import { useAuth } from "./core/auth";
import { allowed, homeFor } from "./core/permissions";
export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: "/", redirect: "/login" },
    { path: "/login", component: () => import("./pages/Login.vue") },
    {
      path: "/teacher",
      component: () => import("./components/AppShell.vue"),
      children: [
        { path: "", redirect: "/teacher/dashboard" },
        { path: "journeys", component: () => import("./pages/Journeys.vue") },
        {
          path: "journeys/cases/:id",
          component: () => import("./pages/teacher/JourneyEditor.vue"),
        },
        {
          path: "journeys/:id",
          component: () => import("./pages/teacher/JourneyReview.vue"),
        },
        { path: "revisions", component: () => import("./pages/Revisions.vue") },
        {
          path: "notifications",
          component: () => import("./pages/Notifications.vue"),
        },
        {
          path: "announcements",
          component: () => import("./pages/teacher/Announcements.vue"),
        },
        {
          path: "dashboard",
          component: () => import("./pages/teacher/Dashboard.vue"),
        },
        {
          path: "classes",
          component: () => import("./pages/teacher/Classes.vue"),
        },
        {
          path: "classes/:id",
          component: () => import("./pages/teacher/Roster.vue"),
        },
        {
          path: "import",
          component: () => import("./pages/teacher/Import.vue"),
        },
        { path: "cases", component: () => import("./pages/teacher/Cases.vue") },
        {
          path: "case-import",
          component: () => import("./pages/teacher/CaseImport.vue"),
        },
        {
          path: "cases/new",
          component: () => import("./pages/teacher/CaseEditor.vue"),
        },
        {
          path: "cases/:id",
          component: () => import("./pages/teacher/CaseEditor.vue"),
        },
        {
          path: "taxonomy",
          component: () => import("./pages/teacher/Taxonomy.vue"),
        },
        {
          path: "assignments",
          component: () => import("./pages/teacher/Assignments.vue"),
        },
        {
          path: "assignments/:id",
          component: () => import("./pages/teacher/AssignmentDetail.vue"),
        },
        {
          path: "assignments/:id/classes/:classID",
          component: () => import("./pages/teacher/AssignmentDetail.vue"),
        },
        {
          path: "grades",
          component: () => import("./pages/teacher/Grades.vue"),
        },
        {
          path: "analysis",
          component: () => import("./pages/teacher/Analysis.vue"),
        },
        {
          path: "ability",
          component: () => import("./pages/teacher/Ability.vue"),
        },
        {
          path: "growth",
          component: () => import("./pages/teacher/Growth.vue"),
        },
        {
          path: "history",
          component: () => import("./pages/teacher/History.vue"),
        },
      ],
    },
    {
      path: "/student",
      component: () => import("./components/AppShell.vue"),
      children: [
        { path: "", redirect: "/student/cases" },
        { path: "journeys", component: () => import("./pages/Journeys.vue") },
        {
          path: "journeys/:assignmentID",
          component: () => import("./pages/student/JourneyPractice.vue"),
        },
        { path: "revisions", component: () => import("./pages/Revisions.vue") },
        {
          path: "notifications",
          component: () => import("./pages/Notifications.vue"),
        },
        {
          path: "training-records",
          component: () => import("./pages/student/TrainingRecords.vue"),
        },
        { path: "types", component: () => import("./pages/student/Types.vue") },
        { path: "cases", component: () => import("./pages/student/Cases.vue") },
        {
          path: "practice/:id/:module?",
          component: () => import("./pages/student/Practice.vue"),
        },
        {
          path: "records",
          component: () => import("./pages/student/Records.vue"),
        },
        {
          path: "records/:id",
          component: () => import("./pages/student/Result.vue"),
        },
        {
          path: "progress",
          component: () => import("./pages/student/Progress.vue"),
        },
        {
          path: "training",
          component: () => import("./pages/student/SpecialTraining.vue"),
        },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/login" },
  ],
});
router.beforeEach(async (to) => {
  const auth = useAuth();
  try {
    await auth.restore();
  } catch {
    return to.path === "/login"
      ? true
      : { path: "/login", query: { connection: "1" } };
  }
  if (to.path === "/login") return auth.user ? homeFor(auth.user.role) : true;
  if (!auth.user) return { path: "/login", query: { next: to.fullPath } };
  if (!allowed(auth.user.role, to.path)) return homeFor(auth.user.role);
  return true;
});
