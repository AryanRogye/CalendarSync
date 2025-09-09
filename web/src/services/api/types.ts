// TypeScript interfaces for API responses
export interface DatabaseStatus {
    connected: boolean;
    responseTime: number; // in milliseconds
    error: string | null;
}

export interface StatusResponse {
    status: string;
    timestamp: string;
    version: string;
    service: string;
    database: DatabaseStatus;
    uptime: string;
}

export interface HealthResponse {
    ok: boolean;
}

export interface SessionDetails {
    authenticated: boolean;
    signInTime: string;
    appleCalendarEmail: string;
    // Note: Password and encryption key are not sent to frontend for security reasons
}

// Generic API response wrapper
export interface ApiResponse<T> {
    success: boolean;
    data?: T;
    message?: string;
}
