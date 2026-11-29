import api from "./api";
import type {
  LoginRequest,
  LoginResponse,
  MessageResponse,
  RegisterRequest,
  RegisterResponse,
} from "../types/auth";

export async function login(payload: LoginRequest): Promise<LoginResponse> {
  const res = await api.post<LoginResponse>("/auth/login", payload);
  return res.data;
}

export async function register(payload: RegisterRequest): Promise<RegisterResponse> {
  const res = await api.post<RegisterResponse>("/auth/register", payload);
  return res.data;
}

export async function verifyEmail(token: string): Promise<MessageResponse> {
  const res = await api.post<MessageResponse>("/auth/verify-email", { token });
  return res.data;
}

export async function resendVerification(email: string): Promise<MessageResponse> {
  const res = await api.post<MessageResponse>("/auth/resend-verification", { email });
  return res.data;
}

export async function forgotPassword(email: string): Promise<MessageResponse> {
  const res = await api.post<MessageResponse>("/auth/forgot-password", { email });
  return res.data;
}

export async function resetPassword(token: string, password: string): Promise<MessageResponse> {
  const res = await api.post<MessageResponse>("/auth/reset-password", { token, password });
  return res.data;
}