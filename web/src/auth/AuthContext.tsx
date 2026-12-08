// Контекст аутентификации: хранит токен, загружает профиль (query me)
// и предоставляет login/logout всем компонентам.
import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from "react";
import { useApolloClient, useQuery } from "@apollo/client";
import { ME } from "../api/operations";
import { TOKEN_KEY } from "../api/client";
import type { User } from "../api/types";

interface AuthState {
  user: User | null;
  loading: boolean;
  signIn: (token: string, user: User) => void;
  signOut: () => void;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const client = useApolloClient();
  const [token, setToken] = useState<string | null>(() => localStorage.getItem(TOKEN_KEY));
  const hasToken = !!token;
  const { data, loading } = useQuery<{ me: User | null }>(ME, { skip: !hasToken, fetchPolicy: "cache-first" });

  const signIn = useCallback(
    (token: string, user: User) => {
      localStorage.setItem(TOKEN_KEY, token);
      setToken(token);
      client.writeQuery({ query: ME, data: { me: { __typename: "User", ...user } } });
    },
    [client],
  );

  const signOut = useCallback(() => {
    localStorage.removeItem(TOKEN_KEY);
    setToken(null);
    void client.clearStore().then(() => client.writeQuery({ query: ME, data: { me: null } }));
  }, [client]);

  const value = useMemo<AuthState>(
    () => ({ user: (hasToken && data?.me) || null, loading: hasToken && loading, signIn, signOut }),
    [data, loading, hasToken, signIn, signOut],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used inside AuthProvider");
  return ctx;
}
