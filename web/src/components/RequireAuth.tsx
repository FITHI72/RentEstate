// Защита маршрутов: страница доступна только вошедшему пользователю
// (и, при необходимости, только указанным ролям).
import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { useAuth } from "../auth/AuthContext";
import type { Role } from "../api/types";
import { Empty, Spinner } from "./ui";

export default function RequireAuth({ roles, children }: { roles?: Role[]; children: ReactNode }) {
  const { user, loading } = useAuth();
  const location = useLocation();
  if (loading) return <Spinner />;
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  if (roles && !roles.includes(user.role)) {
    return <Empty title="Раздел недоступен">У вашей роли нет доступа к этой странице.</Empty>;
  }
  return <>{children}</>;
}
