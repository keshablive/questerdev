import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, RefreshControl, ActivityIndicator, TextInput } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Search, Edit, User, Users, Check, CheckCheck } from 'lucide-react-native';
import { messagingService } from '@/domain/messaging/logic/messaging.service';
import { Conversation } from '@/domain/messaging/types/messaging';
import { NotificationBell } from '@/domain/notification/components';

export default function ConversationsListScreen() {
    const router = useRouter();
    const [conversations, setConversations] = useState<Conversation[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [search, setSearch] = useState('');

    const fetchConversations = useCallback(async () => {
        try {
            const result = await messagingService.getConversations();
            setConversations(result.data || []);
        } catch (error) {
            console.error('Failed to fetch conversations:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
        }
    }, []);

    useEffect(() => {
        fetchConversations();
    }, []);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchConversations();
    };

    const formatTimeAgo = (dateString: string): string => {
        const date = new Date(dateString);
        const now = new Date();
        const diffMs = now.getTime() - date.getTime();
        const diffMins = Math.floor(diffMs / 60000);
        const diffHours = Math.floor(diffMs / 3600000);
        const diffDays = Math.floor(diffMs / 86400000);

        if (diffMins < 1) return 'Now';
        if (diffMins < 60) return `${diffMins}m`;
        if (diffHours < 24) return `${diffHours}h`;
        if (diffDays < 7) return `${diffDays}d`;
        return date.toLocaleDateString([], { month: 'short', day: 'numeric' });
    };

    const getConversationName = (conversation: Conversation): string => {
        if (conversation.type === 'group') {
            return conversation.name || 'Group Chat';
        }
        // For direct chats, find the other participant
        const other = conversation.participants.find(p => p.user?.id !== 'current_user');
        return other?.user?.full_name || 'Unknown';
    };

    const getConversationAvatar = (conversation: Conversation) => {
        if (conversation.type === 'group') {
            return conversation.image_url;
        }
        const other = conversation.participants.find(p => p.user?.id !== 'current_user');
        return other?.user?.avatar_url;
    };

    const getInitials = (conversation: Conversation): string => {
        const name = getConversationName(conversation);
        return name.split(' ').map(n => n[0]).join('').substring(0, 2).toUpperCase();
    };

    const filteredConversations = search
        ? conversations.filter(c => getConversationName(c).toLowerCase().includes(search.toLowerCase()))
        : conversations;

    const renderConversation = ({ item }: { item: Conversation }) => {
        const name = getConversationName(item);
        const avatar = getConversationAvatar(item);
        const initials = getInitials(item);
        const hasUnread = item.unread_count > 0;
        const isOnline = item.type === 'direct' && item.participants.some(p => p.user?.is_online);

        return (
            <TouchableOpacity
                className={`flex-row items-center px-4 py-3 ${hasUnread ? 'bg-indigo-50' : 'bg-white'}`}
                onPress={() => router.push(`/messages/${item.id}` as never)}
                activeOpacity={0.7}
            >
                {/* Avatar */}
                <View className="relative">
                    {avatar ? (
                        <Image source={{ uri: avatar }} className="w-14 h-14 rounded-full" />
                    ) : (
                        <View className={`w-14 h-14 rounded-full items-center justify-center ${item.type === 'group' ? 'bg-purple-100' : 'bg-indigo-100'}`}>
                            {item.type === 'group' ? (
                                <Users size={24} color="#8B5CF6" />
                            ) : (
                                <Text className="text-indigo-600 font-bold text-lg">{initials}</Text>
                            )}
                        </View>
                    )}
                    {isOnline && (
                        <View className="absolute bottom-0 right-0 w-4 h-4 bg-green-500 rounded-full border-2 border-white" />
                    )}
                </View>

                {/* Content */}
                <View className="flex-1 ml-3">
                    <View className="flex-row items-center justify-between">
                        <Text className={`text-base ${hasUnread ? 'font-bold text-gray-900' : 'font-medium text-gray-800'}`} numberOfLines={1}>
                            {name}
                        </Text>
                        <Text className={`text-xs ${hasUnread ? 'text-indigo-600 font-medium' : 'text-gray-400'}`}>
                            {formatTimeAgo(item.last_message_at)}
                        </Text>
                    </View>
                    <View className="flex-row items-center justify-between mt-1">
                        <View className="flex-row items-center flex-1 mr-2">
                            {item.last_message && !hasUnread && (
                                <CheckCheck size={14} color="#10B981" className="mr-1" />
                            )}
                            <Text
                                className={`text-sm ${hasUnread ? 'text-gray-800' : 'text-gray-500'}`}
                                numberOfLines={1}
                            >
                                {item.last_message?.is_deleted
                                    ? 'Message deleted'
                                    : item.last_message?.content || 'No messages yet'
                                }
                            </Text>
                        </View>
                        {hasUnread && (
                            <View className="bg-indigo-600 w-6 h-6 rounded-full items-center justify-center">
                                <Text className="text-white text-xs font-bold">
                                    {item.unread_count > 99 ? '99+' : item.unread_count}
                                </Text>
                            </View>
                        )}
                    </View>
                </View>
            </TouchableOpacity>
        );
    };

    if (loading) {
        return (
            <SafeAreaView className="flex-1 bg-white items-center justify-center">
                <ActivityIndicator size="large" color="#4F46E5" />
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-white">
            {/* Header */}
            <View className="flex-row items-center justify-between px-4 py-3 border-b border-gray-100">
                <Text className="text-2xl font-bold text-gray-900">Messages</Text>
                <View className="flex-row items-center">
                    <TouchableOpacity
                        onPress={() => router.push('/messages/new' as never)}
                        className="p-2 mr-1"
                    >
                        <Edit size={22} color="#4F46E5" />
                    </TouchableOpacity>
                    <NotificationBell color="#374151" />
                </View>
            </View>

            {/* Search */}
            <View className="px-4 py-3 border-b border-gray-100">
                <View className="flex-row items-center bg-gray-100 rounded-xl px-4 py-2">
                    <Search size={18} color="#9CA3AF" />
                    <TextInput
                        className="flex-1 ml-3 text-base text-gray-900"
                        placeholder="Search conversations..."
                        placeholderTextColor="#9CA3AF"
                        value={search}
                        onChangeText={setSearch}
                    />
                </View>
            </View>

            {/* Conversations List */}
            <FlatList
                data={filteredConversations}
                renderItem={renderConversation}
                keyExtractor={(item) => item.id}
                refreshControl={
                    <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
                }
                ItemSeparatorComponent={() => <View className="h-px bg-gray-100 ml-20" />}
                ListEmptyComponent={
                    <View className="flex-1 items-center justify-center py-20">
                        <Users size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4">No conversations yet</Text>
                        <TouchableOpacity
                            className="mt-4 bg-indigo-600 px-6 py-3 rounded-xl"
                            onPress={() => router.push('/messages/new' as never)}
                        >
                            <Text className="text-white font-bold">Start a Chat</Text>
                        </TouchableOpacity>
                    </View>
                }
            />
        </SafeAreaView>
    );
}
