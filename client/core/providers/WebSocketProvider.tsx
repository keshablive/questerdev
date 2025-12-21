import React, { createContext, useContext, useEffect, ReactNode } from 'react';
import { useWebSocket, WebSocketMessage } from '../hooks/useWebSocket';
import { useAuth } from '../../domain/iam/hooks/useAuth';

type WebSocketContextValue = ReturnType<typeof useWebSocket>;

export const WebSocketContext = createContext<WebSocketContextValue | null>(null);

interface WebSocketProviderProps {
    children: ReactNode;
}

export const WebSocketProvider: React.FC<WebSocketProviderProps> = ({ children }) => {
    const ws = useWebSocket();
    const { user } = useAuth();

    // Auto-connect when logged in
    useEffect(() => {
        if (user) {
            ws.connect();
        } else {
            ws.disconnect();
        }
    }, [user]);

    return (
        <WebSocketContext.Provider value={ws}>
            {children}
        </WebSocketContext.Provider>
    );
};

export const useWebSocketContext = () => {
    const context = useContext(WebSocketContext);
    if (!context) {
        throw new Error('useWebSocketContext must be used within a WebSocketProvider');
    }
    return context;
};

export default WebSocketProvider;
