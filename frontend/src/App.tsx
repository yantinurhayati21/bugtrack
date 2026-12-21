import { useEffect } from "react";
import { Navigate, Route, Routes, useLocation } from "react-router";
import { useAuth } from "./lib/auth";
import { Layout } from "./components/Layout";
import { PageLoader } from "./components/ui";
import { LoginPage, RegisterPage } from "./pages/AuthPages";
import { DashboardPage } from "./pages/DashboardPage";
import { BugsPage } from "./pages/BugsPage";
import { BugDetailPage } from "./pages/BugDetailPage";
import { NewBugPage } from "./pages/NewBugPage";
import { ProjectsPage } from "./pages/ProjectsPage";
import { NotFoundPage } from "./pages/NotFoundPage";

function RequireAuth() {
  const { user, loading } = useAuth();
  const location = useLocation();
  if (loading) return <PageLoader />;
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />;
  return <Layout />;
}

const titles: [RegExp, string][] = [
  [/^\/$/, "Dashboard"],
  [/^\/bugs\/new/, "Report a bug"],
  [/^\/bugs\/\d+/, "Bug"],
  [/^\/bugs/, "Bugs"],
  [/^\/projects/, "Projects"],
  [/^\/login/, "Sign in"],
  [/^\/register/, "Create account"],
];

export default function App() {
  const { pathname } = useLocation();
  useEffect(() => {
    const t = titles.find(([re]) => re.test(pathname))?.[1];
    document.title = t ? `${t} · BugTrack` : "BugTrack";
  }, [pathname]);

  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />
      <Route element={<RequireAuth />}>
        <Route index element={<DashboardPage />} />
        <Route path="bugs" element={<BugsPage />} />
        <Route path="bugs/new" element={<NewBugPage />} />
        <Route path="bugs/:id" element={<BugDetailPage />} />
        <Route path="projects" element={<ProjectsPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  );
}
