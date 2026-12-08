// Типы данных GraphQL API (соответствуют gateway/graph/schema.graphqls).

export type Role = "TENANT" | "LANDLORD" | "ADMIN";
export type PropertyType = "APARTMENT" | "HOUSE" | "ROOM" | "COMMERCIAL";
export type PropertyStatus = "AVAILABLE" | "RENTED" | "ARCHIVED";
export type ApplicationStatus = "PENDING" | "APPROVED" | "REJECTED";
export type LeaseStatus = "ACTIVE" | "COMPLETED" | "TERMINATED";
export type PaymentStatus = "PENDING" | "PAID" | "OVERDUE";

export interface User {
  id: string;
  email: string;
  fullName: string;
  phone: string;
  role: Role;
}

export interface Photo {
  id: string;
  url: string;
}

export interface Property {
  id: string;
  title: string;
  description: string;
  type: PropertyType;
  city: string;
  address: string;
  area: number;
  rooms: number;
  floor: number;
  pricePerMonth: number;
  deposit: number;
  status: PropertyStatus;
  photos: Photo[];
  owner?: Pick<User, "id" | "fullName" | "phone" | "email"> | null;
  createdAt: string;
}

export interface Application {
  id: string;
  message: string;
  startDate: string;
  months: number;
  status: ApplicationStatus;
  createdAt: string;
  property?: Pick<Property, "id" | "title" | "city" | "address" | "pricePerMonth"> | null;
  tenant?: Pick<User, "id" | "fullName" | "phone" | "email"> | null;
  landlord?: Pick<User, "id" | "fullName"> | null;
}

export interface Payment {
  id: string;
  period: string;
  dueDate: string;
  amount: number;
  status: PaymentStatus;
  paidAt?: string | null;
}

export interface Lease {
  id: string;
  number: string;
  startDate: string;
  endDate: string;
  monthlyRent: number;
  deposit: number;
  status: LeaseStatus;
  createdAt: string;
  payments: Payment[];
  property?: Pick<Property, "id" | "title" | "city" | "address"> | null;
  tenant?: Pick<User, "id" | "fullName" | "phone"> | null;
  landlord?: Pick<User, "id" | "fullName" | "phone"> | null;
}

export interface SyncRecord {
  id: string;
  eventType: string;
  entityId: string;
  onecObject: string;
  onecRef: string;
  status: string;
  error: string;
  attempts: number;
  createdAt: string;
}

export const PROPERTY_TYPE_LABEL: Record<PropertyType, string> = {
  APARTMENT: "Квартира",
  HOUSE: "Дом",
  ROOM: "Комната",
  COMMERCIAL: "Коммерческая",
};

export const PROPERTY_STATUS_LABEL: Record<PropertyStatus, string> = {
  AVAILABLE: "Свободен",
  RENTED: "Сдан",
  ARCHIVED: "В архиве",
};

export const APPLICATION_STATUS_LABEL: Record<ApplicationStatus, string> = {
  PENDING: "На рассмотрении",
  APPROVED: "Одобрена",
  REJECTED: "Отклонена",
};

export const LEASE_STATUS_LABEL: Record<LeaseStatus, string> = {
  ACTIVE: "Действует",
  COMPLETED: "Завершён",
  TERMINATED: "Расторгнут",
};

export const PAYMENT_STATUS_LABEL: Record<PaymentStatus, string> = {
  PENDING: "К оплате",
  PAID: "Оплачен",
  OVERDUE: "Просрочен",
};

export const ROLE_LABEL: Record<Role, string> = {
  TENANT: "Арендатор",
  LANDLORD: "Арендодатель",
  ADMIN: "Администратор",
};
