import React, { useState, useEffect, useCallback, memo } from 'react';
import { View, Text, TouchableOpacity } from 'react-native';
import { useRouter } from 'expo-router';
import { Bell } from 'lucide-react-native';
import { notificationService } from '@/core/services/notification.service';
import { useOptionalWebSocket } from '@/core/hooks';

interface NotificationBellProps {
    color?: string;
    size?: number;
}

/**
 * Notification bell component with unread count badge
 * Uses WebSocket for real-time updates when available, falls back to polling
 */
export const NotificationBell = memo(function NotificationBell({
    color = '#111827',
    size = 24
}: NotificationBellProps) {
    const router = useRouter();
    const [unreadCount, setUnreadCount] = useState(0);

    // Use optional WebSocket hook - returns null if not in provider
    const wsContext = useOptionalWebSocket();

    const fetchUnreadCount = useCallback(async () => {
        try {
            const count = await notificationService.getUnreadCount();
            setUnreadCount(count);
        } catch (error) {
            console.error('Failed to fetch unread count:', error);
        }
    }, []);

    useEffect(() => {
        // Initial fetch
        fetchUnreadCount();

        // Poll for updates every 30 seconds as fallback
        const interval = setInterval(fetchUnreadCount, 30000);

        // Subscribe to WebSocket events for real-time updates
        let unsubscribeToast: (() => void) | null = null;
        let unsubscribeNotification: (() => void) | null = null;

        if (wsContext) {
            // When a toast arrives (new notification), increment the count
            unsubscribeToast = wsContext.subscribe('toast', () => {
                setUnreadCount(prev => prev + 1);
            });

            // Also subscribe to explicit notification events
            unsubscribeNotification = wsContext.subscribe('notification', () => {
                setUnreadCount(prev => prev + 1);
            });
        }

        return () => {
            clearInterval(interval);
            if (unsubscribeToast) unsubscribeToast();
            if (unsubscribeNotification) unsubscribeNotification();
        };
    }, [wsContext, fetchUnreadCount]);

    const handlePress = () => {
        router.push('/notifications' as never);
    };

    return (
        <TouchableOpacity
            onPress={handlePress}
            className="p-2 relative"
            accessibilityLabel={`Notifications${unreadCount > 0 ? `, ${unreadCount} unread` : ''}`}
        >
            <Bell size={size} color={color} />
            {unreadCount > 0 && (
                <View className="absolute -top-0 -right-0 bg-red-500 rounded-full min-w-[18px] h-[18px] items-center justify-center px-1">
                    <Text className="text-white text-xs font-bold">
                        {unreadCount > 99 ? '99+' : unreadCount}
                    </Text>
                </View>
            )}
        </TouchableOpacity>
    );
});

// Default export for backwards compatibility
export default NotificationBell;
