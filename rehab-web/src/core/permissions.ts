export const isTeacher = (role: string) =>
  role === "teacher" || role === "admin";
export function homeFor(role: string): string {
  return isTeacher(role)
    ? "/teacher/dashboard"
    : role === "student"
      ? "/student/cases"
      : "/login";
}
export function allowed(role: string, path: string): boolean {
  return (
    (isTeacher(role) && path.startsWith("/teacher/")) ||
    (role === "student" && path.startsWith("/student/"))
  );
}
