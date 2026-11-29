export interface LoginRequest {
  identifier: string; // email atau username
  password: string;
}

export interface AuthUser {
  id: number;
  username: string;
  email: string;
}

export interface LoginResponse {
  token: string;
  user: AuthUser;
}

// Pendaftaran tidak langsung login; email harus diverifikasi dulu.
export interface RegisterResponse {
  message: string;
  email: string;
  verification_required: boolean;
  email_sent: boolean;
}

export interface MessageResponse {
  message: string;
}

export interface RegisterRequest {
  age: number;
  username: string;
  email: string;
  password: string;
}