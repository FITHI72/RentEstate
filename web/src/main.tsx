// Точка входа фронтенда: провайдеры Apollo и аутентификации, маршруты.
import React from "react";
import ReactDOM from "react-dom/client";
import { ApolloProvider } from "@apollo/client";
import { BrowserRouter, Route, Routes } from "react-router-dom";
import { client } from "./api/client";
import { AuthProvider } from "./auth/AuthContext";
import Layout from "./components/Layout";
import RequireAuth from "./components/RequireAuth";
import { Empty } from "./components/ui";
import CatalogPage from "./pages/CatalogPage";
import PropertyPage from "./pages/PropertyPage";
import { LoginPage, RegisterPage } from "./pages/AuthPages";
import { MyPropertiesPage, PropertyFormPage } from "./pages/MyPropertiesPage";
import ApplicationsPage from "./pages/ApplicationsPage";
import { LeaseDetailsPage, LeasesPage } from "./pages/LeasesPage";
import AdminSyncPage from "./pages/AdminSyncPage";
import "./styles.css";

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <ApolloProvider client={client}>
      <AuthProvider>
        <BrowserRouter>
          <Routes>
            <Route element={<Layout />}>
              <Route index element={<CatalogPage />} />
              <Route path="properties/:id" element={<PropertyPage />} />
              <Route path="login" element={<LoginPage />} />
              <Route path="register" element={<RegisterPage />} />
              <Route path="my/properties" element={<RequireAuth roles={["LANDLORD"]}><MyPropertiesPage /></RequireAuth>} />
              <Route path="my/properties/new" element={<RequireAuth roles={["LANDLORD"]}><PropertyFormPage /></RequireAuth>} />
              <Route path="my/properties/:id/edit" element={<RequireAuth roles={["LANDLORD"]}><PropertyFormPage /></RequireAuth>} />
              <Route path="applications" element={<RequireAuth roles={["TENANT", "LANDLORD"]}><ApplicationsPage /></RequireAuth>} />
              <Route path="leases" element={<RequireAuth><LeasesPage /></RequireAuth>} />
              <Route path="leases/:id" element={<RequireAuth><LeaseDetailsPage /></RequireAuth>} />
              <Route path="admin/sync" element={<RequireAuth roles={["ADMIN"]}><AdminSyncPage /></RequireAuth>} />
              <Route path="*" element={<Empty title="Страница не найдена" />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </AuthProvider>
    </ApolloProvider>
  </React.StrictMode>,
);
