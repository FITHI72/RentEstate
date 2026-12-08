// Вход и регистрация.
import { useState, type FormEvent } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useMutation } from "@apollo/client";
import { LOGIN, REGISTER } from "../api/operations";
import { errorText } from "../api/client";
import type { Role, User } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import { ErrorBox } from "../components/ui";

type AuthResult = { token: string; user: User };

export function LoginPage() {
  const { signIn } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [form, setForm] = useState({ email: "", password: "" });
  const [login, { loading, error }] = useMutation<{ login: AuthResult }>(LOGIN);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    try {
      const { data } = await login({ variables: form });
      if (data) {
        signIn(data.login.token, data.login.user);
        navigate((location.state as { from?: string } | null)?.from ?? "/");
      }
    } catch {
      /* ошибка показывается из error */
    }
  };

  return (
    <div className="auth-box card">
      <h1>Вход</h1>
      <form className="form" onSubmit={submit}>
        <label>
          Email
          <input type="email" required autoComplete="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
        </label>
        <label>
          Пароль
          <input type="password" required autoComplete="current-password" value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })} />
        </label>
        <ErrorBox text={error && errorText(error)} />
        <button className="btn btn-primary btn-block" disabled={loading}>
          {loading ? "Вход…" : "Войти"}
        </button>
      </form>
      <div className="auth-foot">
        Нет учётной записи? <Link to="/register">Зарегистрируйтесь</Link>
      </div>
    </div>
  );
}

export function RegisterPage() {
  const { signIn } = useAuth();
  const navigate = useNavigate();
  const [form, setForm] = useState({ fullName: "", email: "", phone: "", password: "", role: "TENANT" as Role });
  const [register, { loading, error }] = useMutation<{ register: AuthResult }>(REGISTER);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    try {
      const { data } = await register({ variables: { input: form } });
      if (data) {
        signIn(data.register.token, data.register.user);
        navigate(form.role === "LANDLORD" ? "/my/properties" : "/");
      }
    } catch {
      /* ошибка показывается из error */
    }
  };

  return (
    <div className="auth-box card">
      <h1>Регистрация</h1>
      <form className="form" onSubmit={submit}>
        <div className="role-switch">
          {(["TENANT", "LANDLORD"] as Role[]).map((r) => (
            <button type="button" key={r} className={form.role === r ? "active" : ""} onClick={() => setForm({ ...form, role: r })}>
              {r === "TENANT" ? "Ищу жильё" : "Сдаю недвижимость"}
            </button>
          ))}
        </div>
        <label>
          ФИО
          <input required value={form.fullName} onChange={(e) => setForm({ ...form, fullName: e.target.value })} />
        </label>
        <label>
          Email
          <input type="email" required value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
        </label>
        <label>
          Телефон
          <input value={form.phone} placeholder="+7 900 000-00-00" onChange={(e) => setForm({ ...form, phone: e.target.value })} />
        </label>
        <label>
          Пароль
          <input type="password" required minLength={6} value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
        </label>
        <ErrorBox text={error && errorText(error)} />
        <button className="btn btn-primary btn-block" disabled={loading}>
          {loading ? "Создание…" : "Создать учётную запись"}
        </button>
      </form>
      <div className="auth-foot">
        Уже зарегистрированы? <Link to="/login">Войдите</Link>
      </div>
    </div>
  );
}
