
import { useEffect, useState, type CSSProperties } from 'react'
import Loading from './components/Loading'
import ServerStatus from './components/ServerStatus'
import { getServerStatus } from './services/api';
import type { StatusResponse } from './services/api/types';


const App = () => {

    const [appMounted, setAppMounted] = useState(false);
    const [serverStatus, setServerStatus] = useState<StatusResponse>();

    const getSession = async () => {
        let status = await getServerStatus();
        setServerStatus(status);
    }

    /// Runs once when the component is mounted
    useEffect(() => {
        if (appMounted) return;

        const controller = new AbortController();

        console.log("App component mounted");
        setAppMounted(true);

        getSession();

        return () => {
            controller.abort(); // Cleanup
        };
    }, [])

    return (
        <div style={containerStyle}>
            <main>

                <ServerStatus
                    status={serverStatus}
                />


                <div style={{ display: 'flex', flexDirection: 'column', height: '50px', alignItems: 'center', gap: '10px' }}>
                    <p>Please Wait While We Load Your Data...</p>
                    <Loading size='small' />
                </div>

            </main>
        </div>
    )
}

const containerStyle: CSSProperties = {
    padding: 16,
    margin: '0 auto',
    maxWidth: 720,
}

export default App
