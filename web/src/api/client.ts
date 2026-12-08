// Apollo Client: единственная точка обращения фронтенда к API Gateway.
// createUploadLink поддерживает загрузку файлов (GraphQL multipart request).
import { ApolloClient, ApolloLink, InMemoryCache, from } from "@apollo/client";
import { onError } from "@apollo/client/link/error";
import createUploadLink from "apollo-upload-client/createUploadLink.mjs";

export const TOKEN_KEY = "rentestate.token";

const authLink = new ApolloLink((operation, forward) => {
  const token = localStorage.getItem(TOKEN_KEY);
  if (token) {
    operation.setContext(({ headers = {} }) => ({
      headers: { ...headers, Authorization: `Bearer ${token}` },
    }));
  }
  return forward(operation);
});

// Истёкший токен: шлюз отвечает 401 — выходим из учётной записи.
const errorLink = onError(({ networkError }) => {
  if (networkError && "statusCode" in networkError && networkError.statusCode === 401) {
    localStorage.removeItem(TOKEN_KEY);
    window.location.assign("/login");
  }
});

const uploadLink = createUploadLink({
  uri: "/graphql",
  headers: { "Apollo-Require-Preflight": "true" },
});

export const client = new ApolloClient({
  link: from([errorLink, authLink, uploadLink]),
  cache: new InMemoryCache(),
  defaultOptions: {
    watchQuery: { fetchPolicy: "cache-and-network" },
  },
});

/** Текст ошибки GraphQL для показа пользователю. */
export function errorText(err: unknown): string {
  if (!err) return "";
  const e = err as { graphQLErrors?: { message: string }[]; networkError?: unknown; message?: string };
  if (e.graphQLErrors && e.graphQLErrors.length > 0) return e.graphQLErrors[0].message;
  if (e.networkError) return "Сервер недоступен. Проверьте соединение и повторите попытку.";
  return e.message ?? "Неизвестная ошибка";
}
