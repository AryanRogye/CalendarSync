// API service for communicating with Go backend

export interface ServiceStatus {
    isRunning: boolean;
    lastSync: string | null;
    error: string | null;
}

export interface SessionDetails {
    authenticated: boolean;
    signInTime: string;
    appleCalendarEmail: string;
    // Note: Password and encryption key are not sent to frontend for security reasons
}

// type Session struct {
// 	Authenticated                           bool
// 	SignInTime                              time.Time
// 	AppleCalendarEmail                      string
// 	AppCalendarAppSpecificPasswordEncrypted string
// 	EncryptionKey                           []byte
// }

class ApiService {
    private baseUrl: string;

    constructor(baseUrl: string = 'http://127.0.0.1:8080') {
        this.baseUrl = baseUrl;
    }

    // Generic fetch wrapper with error handling
    private async fetchApi<T>(endpoint: string, options?: RequestInit): Promise<T> {
        try {
            const response = await fetch(`${this.baseUrl}${endpoint}`, {
                headers: {
                    'Content-Type': 'application/json',
                    ...options?.headers,
                },
                ...options,
            });

            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }

            return await response.json();
        } catch (error) {
            console.error(`API Error (${endpoint}):`, error);
            throw error;
        }
    }

    // Check if the Go service is running
    async getServiceStatus(): Promise<ServiceStatus> {
        return this.fetchApi<ServiceStatus>('/api/status');
    }

    async getSessionDetails(): Promise<{ success: boolean; message: string }> {
        return this.fetchApi('/api/get_session_details');
    }

    // // Get recent logs
    // async getLogs(limit: number = 50): Promise<string[]> {
    //     return this.fetchApi<string[]>(`/api/logs?limit=${limit}`);
    // }
}

// Export a singleton instance
export const apiService = new ApiService();

// Export the class for custom instances
export default ApiService;
