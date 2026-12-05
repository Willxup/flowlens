import { lazy, Suspense } from "react";
import type { FlowLensDataSource } from "../api/source";
import { LoginPage } from "../features/auth/LoginPage";
import { LoadingScreen } from "./LoadingScreen";

const DashboardPage = lazy(async () => {
  const module = await import("../features/dashboard/DashboardPage");
  return { default: module.DashboardPage };
});

export function App({ source }: { source: FlowLensDataSource }) {
  const login = !source.demo && window.location.pathname === "/login";
  const navigate = (path: string) => window.location.replace(path);
  if (login)
    return <LoginPage source={source} onAuthenticated={() => navigate("/")} />;
  return (
    <Suspense fallback={<LoadingScreen />}>
      <DashboardPage
        source={source}
        onUnauthorized={() => navigate("/login")}
      />
    </Suspense>
  );
}
