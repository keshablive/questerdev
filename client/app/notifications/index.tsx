import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, RefreshControl, ActivityIndicator } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Bell, BellOff, Check, CheckCheck, Settings, Trash2 } from 'lucide-react-native';
import { notificationService, Notification } from '@/core/services/notification.service';

type FilterType = 'all' | 'unread';

export default function NotificationInboxScreen() {
    const router = useRouter();
    const [notifications, setNotifications] = useState<Notification[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [filter, setFilter] = useState<FilterType>('all');
    const [unreadCount, setUnreadCount] = useState(0);

    const fetchNotifications = useCallback(async () => {
        try {
            const result = await notificationService.getNotifications(1);
            setNotifications(result.data || []);
            const count = await notificationService.getUnreadCount();
            setUnreadCount(count);
        } catch (error) {
            console.error('Failed to fetch notifications:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
        }
    }, []);

    useEffect(() => {
        fetchNotifications();
    }, []);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchNotifications();
    };

    const handleMarkAsRead = async (id: string) => {
        try {
            await notificationService.markAsRead(id);
            setNotifications(prev =>
                prev.map(n => n.id === id ? { ...n, is_read: true } : n)
            );
            setUnreadCount(prev => Math.max(0, prev - 1));
        } catch (error) {
            console.error('Failed to mark as read:', error);
        }
    };

    const handleMarkAllAsRead = async () => {
        try {
            await notificationService.markAllAsRead();
            setNotifications(prev => prev.map(n => ({ ...n, is_read: true })));
            setUnreadCount(0);
        } catch (error) {
            console.error('Failed to mark all as read:', error);
        }
    };

    const getTimeAgo = (dateString: string): string => {
        const date = new Date(dateString);
        const now = new Date();
        const diffMs = now.getTime() - date.getTime();
        const diffMins = Math.floor(diffMs / 60000);
        const diffHours = Math.floor(diffMs / 3600000);
        const diffDays = Math.floor(diffMs / 86400000);

        if (diffMins < 1) return 'Just now';
        if (diffMins < 60) return `${diffMins}m ago`;
        if (diffHours < 24) return `${diffHours}h ago`;
        if (diffDays < 7) return `${diffDays}d ago`;
        return date.toLocaleDateString();
    };

    const getNotificationColor = (type: string): string => {
        switch (type) {
            case 'xp_gained': return '#EAB308';
            case 'level_up': return '#8B5CF6';
            case 'badge_unlocked': return '#F59E0B';
            case 'quest_complete': return '#10B981';
            case 'course_completed': return '#6366F1';
            case 'low_stock': return '#EF4444';
            case 'new_order': return '#3B82F6';
            case 'new_message': return '#EC4899';
            default: return '#6B7280';
        }
    };

    const filteredNotifications = filter === 'unread'
        ? notifications.filter(n => !n.is_read)
        : notifications;

    const renderNotification = ({ item }: { item: Notification }) => (
        <TouchableOpacity
            className={`flex-row p-4 border-b border-gray-100 ${!item.is_read ? 'bg-indigo-50' : 'bg-white'}`}
            onPress={() => !item.is_read && handleMarkAsRead(item.id)}
            activeOpacity={0.7}
        >
            <View
                className="w-10 h-10 rounded-full items-center justify-center mr-3"
                style={{ backgroundColor: getNotificationColor(item.type) + '20' }}
            >
                <Text className="text-lg">{item.icon || '🔔'}</Text>
            </View>
            <View className="flex-1">
                <View className="flex-row items-center justify-between">
                    <Text className={`font-semibold ${!item.is_read ? 'text-gray-900' : 'text-gray-700'}`}>
                        {item.title}
                    </Text>
                    {!item.is_read && (
                        <View className="w-2 h-2 rounded-full bg-indigo-500" />
                    )}
                </View>
                <Text className="text-gray-600 text-sm mt-0.5" numberOfLines={2}>
                    {item.body}
                </Text>
                <Text className="text-gray-400 text-xs mt-1">
                    {getTimeAgo(item.created_at)}
                </Text>
            </View>
        </TouchableOpacity>
    );

    const EmptyState = () => (
        <View className="flex-1 items-center justify-center py-20">
            <View className="w-20 h-20 bg-gray-100 rounded-full items-center justify-center mb-4">
                <BellOff size={40} color="#9CA3AF" />
            </View>
            <Text className="text-gray-900 font-bold text-lg">No notifications</Text>
            <Text className="text-gray-500 text-center px-8 mt-1">
                {filter === 'unread'
                    ? "You're all caught up!"
                    : "You don't have any notifications yet"}
            </Text>
        </View>
    );

    if (loading) {
        return (
            <SafeAreaView className="flex-1 bg-gray-50 items-center justify-center">
                <ActivityIndicator size="large" color="#4F46E5" />
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-gray-50">
            {/* Header */}
            <View className="flex-row items-center px-4 py-3 bg-white border-b border-gray-100">
                <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                    <ArrowLeft size={24} color="#111827" />
                </TouchableOpacity>
                <View className="flex-1 ml-2">
                    <Text className="text-xl font-bold text-gray-900">Notifications</Text>
                    {unreadCount > 0 && (
                        <Text className="text-indigo-600 text-sm">{unreadCount} unread</Text>
                    )}
                </View>
                <TouchableOpacity
                    onPress={() => router.push('/settings/notifications' as never)}
                    className="p-2"
                >
                    <Settings size={20} color="#6B7280" />
                </TouchableOpacity>
            </View>

            {/* Filter Tabs + Mark All */}
            <View className="flex-row items-center px-4 py-2 bg-white border-b border-gray-100">
                <View className="flex-row flex-1">
                    <TouchableOpacity
                        className={`px-4 py-2 rounded-full mr-2 ${filter === 'all' ? 'bg-indigo-100' : 'bg-gray-100'}`}
                        onPress={() => setFilter('all')}
                    >
                        <Text className={filter === 'all' ? 'text-indigo-700 font-medium' : 'text-gray-600'}>
                            All
                        </Text>
                    </TouchableOpacity>
                    <TouchableOpacity
                        className={`px-4 py-2 rounded-full ${filter === 'unread' ? 'bg-indigo-100' : 'bg-gray-100'}`}
                        onPress={() => setFilter('unread')}
                    >
                        <Text className={filter === 'unread' ? 'text-indigo-700 font-medium' : 'text-gray-600'}>
                            Unread {unreadCount > 0 && `(${unreadCount})`}
                        </Text>
                    </TouchableOpacity>
                </View>
                {unreadCount > 0 && (
                    <TouchableOpacity
                        className="flex-row items-center px-3 py-2"
                        onPress={handleMarkAllAsRead}
                    >
                        <CheckCheck size={16} color="#4F46E5" />
                        <Text className="text-indigo-600 text-sm ml-1">Mark all read</Text>
                    </TouchableOpacity>
                )}
            </View>

            {/* Notification List */}
            <FlatList
                data={filteredNotifications}
                renderItem={renderNotification}
                keyExtractor={(item) => item.id}
                contentContainerStyle={{ flexGrow: 1 }}
                refreshControl={
                    <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
                }
                ListEmptyComponent={EmptyState}
            />
        </SafeAreaView>
    );
}
