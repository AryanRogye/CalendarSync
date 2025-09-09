import { apiClient } from './client';
import type { StatusResponse, HealthResponse } from './types';

// Status/Health API calls
export async function getServerStatus(): Promise<StatusResponse> {
    const response = await apiClient.get<StatusResponse>('/api/status');
    return response.data;
}

export async function getServerHealth(): Promise<HealthResponse> {
    const response = await apiClient.get<HealthResponse>('/api/health');
    return response.data;
}
