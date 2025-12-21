import { useContext, Context } from 'react';

/**
 * Hook that safely attempts to use WebSocket context.
 * Returns null if not wrapped in WebSocketProvider.
 * 
 * @example
 * const ws = useOptionalWebSocket();
 * if (ws) {
 *   ws.subscribe('notification', handleNotification);
 * }
 */
export function useOptionalWebSocket() {
    try {
        // Import dynamically to avoid circular dependencies and allow graceful fallback
        // eslint-disable-next-line @typescript-eslint/no-require-imports
        const WebSocketProviderModule = require('@/core/providers/WebSocketProvider');
        const WebSocketContext = WebSocketProviderModule.WebSocketContext as Context<unknown>;

        // eslint-disable-next-line react-hooks/rules-of-hooks
        const context = useContext(WebSocketContext);

        if (!context) {
            return null;
        }

        // Return the context - caller should use optional chaining
        return context as {
            subscribe: (type: string, handler: (msg: unknown) => void) => () => void;
            isConnected: boolean;
            connect: () => void;
            disconnect: () => void;
        };
    } catch {
        return null;
    }
}
