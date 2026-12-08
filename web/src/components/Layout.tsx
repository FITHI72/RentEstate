// Общий каркас страниц: шапка с навигацией по ролям и подвал.
import { NavLink, Outlet, useNavigate } from "react-router-dom";
import { useAuth } from "../auth/AuthContext";
import { ROLE_LABEL } from "../api/types";

export default function Layout() {
  const { user, signOut } = useAuth();
  const navigate = useNavigate();

  return (
    <div className="app">
      <header className="header">
        <div className="container header-inner">
          <NavLink to="/" className="logo">
            <svg viewBox="0 0 32 32" width="28" height="28" aria-hidden>
              <rect width="32" height="32" rx="7" fill="#12324a" />
              <path d="M7 16 16 8l9 8v9H19v-6h-6v6H7z" fill="#2fb8a3" />
            </svg>
            <b>
              Rent<span>Estate</span>
            </b>
          </NavLink>
          <nav className="nav">
            <NavLink to="/" end>
              Каталог
            </NavLink>
            {user?.role === "LANDLORD" && <NavLink to="/my/properties">Мои объекты</NavLink>}
            {user && user.role !== "ADMIN" && <NavLink to="/applications">Заявки</NavLink>}
            {user && <NavLink to="/leases">Договоры</NavLink>}
            {user?.role === "ADMIN" && <NavLink to="/admin/sync">Обмен с 1С</NavLink>}
          </nav>
          <div className="header-user">
            {user ? (
              <>
                <div className="user-chip">
                  <span className="user-name">{user.fullName}</span>
                  <span className="user-role">{ROLE_LABEL[user.role]}</span>
                </div>
                <button
                  className="btn btn-ghost btn-sm"
                  onClick={() => {
                    signOut();
                    navigate("/");
                  }}
                >
                  Выйти
                </button>
              </>
            ) : (
              <>
                <NavLink to="/login" className="btn btn-ghost btn-sm">
                  Войти
                </NavLink>
                <NavLink to="/register" className="btn btn-primary btn-sm">
                  Регистрация
                </NavLink>
              </>
            )}
          </div>
        </div>
      </header>
      <main className="container main">
        <Outlet />
      </main>
      <footer className="footer">
        <div className="container">RentEstate · прототип системы управления арендой недвижимости · 2026</div>
      </footer>
    </div>
  );
}
