import React from 'react';
import type { StatusResponse } from '../services/api';
import './ServerStatus.css';


interface ServerStatusProps {
    status?: StatusResponse | null;
}

const ServerStatus: React.FC<ServerStatusProps> = ({ status }) => {
    if (!status) return <div>No status data available.</div>;
    return (
        <div className="card">
            <h2 className="title">Server Status</h2>
            <ul className="list">
                <li className="item">
                    <strong>Status:</strong>{' '}
                    <span className={
                        status.status === 'ok'
                            ? 'status-ok'
                            : status.status === 'degraded'
                            ? 'status-degraded'
                            : 'status-error'
                    }>
                        {status.status}
                    </span>
                </li>
                <li className="item"><strong>Service:</strong> {status.service}</li>
                <li className="item"><strong>Version:</strong> {status.version}</li>
                <li className="item"><strong>Uptime:</strong> {status.uptime}</li>
                <li className="item"><strong>Timestamp:</strong> {new Date(status.timestamp).toLocaleString()}</li>
                <li className="item"><strong>Database Connected:</strong> {status.database.connected ? 'Yes' : 'No'}</li>
                {status.database.responseTime && (
                    <li className="item"><strong>DB Response Time:</strong> {status.database.responseTime}</li>
                )}
                {status.database.error && (
                    <li className="item status-error"><strong>DB Error:</strong> {status.database.error}</li>
                )}
            </ul>
        </div>
    );
};

export default ServerStatus;
