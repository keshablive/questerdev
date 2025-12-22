import React, { useState, useEffect, useRef, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, TextInput, ActivityIndicator, Alert, KeyboardAvoidingView, Platform, Dimensions } from 'react-native';
import { useRouter, useLocalSearchParams } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Phone, Video, MoreVertical, Send, Image as ImageIcon, Smile, User, Users, Check, CheckCheck } from 'lucide-react-native';
import { messagingService } from '@/domain/messaging/logic/messaging.service';
import { Conversation, Message } from '@/domain/messaging/types/messaging';

export default function ChatScreen() {
    const router = useRouter();
    const { id } = useLocalSearchParams<{ id: string }>();
    const [conversation, setConversation] = useState<Conversation | null>(null);
    const [messages, setMessages] = useState<Message[]>([]);
    const [loading, setLoading] = useState(true);
    const [newMessage, setNewMessage] = useState('');
    const [sending, setSending] = useState(false);
    const flatListRef = useRef<FlatList>(null);

    useEffect(() => {
        if (id) fetchData();
    }, [id]);

    const fetchData = async () => {
        try {
            const [convData, messagesData] = await Promise.all([
                messagingService.getConversation(id!),
                messagingService.getMessages(id!),
            ]);
            setConversation(convData);
            setMessages((messagesData.data || []).reverse()); // Reverse to show oldest first

            // Mark as read
            messagingService.markConversationRead(id!).catch(() => { });
        } catch (error) {
            console.error('Failed to fetch chat:', error);
            Alert.alert('Error', 'Failed to load chat');
        } finally {
            setLoading(false);
        }
    };

    const handleSend = async () => {
        if (!newMessage.trim() || !id) return;

        const content = newMessage.trim();
        setNewMessage('');
        setSending(true);

        // Optimistic update
        const tempMessage: Message = {
            id: `temp-${Date.now()}`,
            conversation_id: id,
            sender_id: 'current_user',
            content,
            message_type: 'text',
            is_edited: false,
            created_at: new Date().toISOString(),
        };
        setMessages(prev => [...prev, tempMessage]);

        try {
            const sent = await messagingService.sendMessage(id, { content });
            setMessages(prev => prev.map(m => m.id === tempMessage.id ? sent : m));
        } catch (error) {
            Alert.alert('Error', 'Failed to send message');
            setMessages(prev => prev.filter(m => m.id !== tempMessage.id));
        } finally {
            setSending(false);
        }

        setTimeout(() => flatListRef.current?.scrollToEnd({ animated: true }), 100);
    };

    const handleDeleteMessage = (messageId: string) => {
        Alert.alert(
            'Delete Message',
            'Are you sure you want to delete this message?',
            [
                { text: 'Cancel', style: 'cancel' },
                {
                    text: 'Delete',
                    style: 'destructive',
                    onPress: async () => {
                        try {
                            await messagingService.deleteMessage(messageId);
                            setMessages(prev => prev.map(m =>
                                m.id === messageId ? { ...m, is_deleted: true, content: 'Message deleted' } : m
                            ));
                        } catch (error) {
                            Alert.alert('Error', 'Failed to delete message');
                        }
                    }
                }
            ]
        );
    };

    const getConversationName = (): string => {
        if (!conversation) return '';
        if (conversation.type === 'group') return conversation.name || 'Group Chat';
        const other = conversation.participants.find(p => p.user?.id !== 'current_user');
        return other?.user?.full_name || 'Unknown';
    };

    const formatTime = (dateString: string): string => {
        return new Date(dateString).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    };

    const formatDate = (dateString: string): string => {
        const date = new Date(dateString);
        const today = new Date();
        const yesterday = new Date(today);
        yesterday.setDate(yesterday.getDate() - 1);

        if (date.toDateString() === today.toDateString()) return 'Today';
        if (date.toDateString() === yesterday.toDateString()) return 'Yesterday';
        return date.toLocaleDateString([], { weekday: 'long', month: 'short', day: 'numeric' });
    };

    const shouldShowDate = (index: number): boolean => {
        if (index === 0) return true;
        const curr = new Date(messages[index].created_at).toDateString();
        const prev = new Date(messages[index - 1].created_at).toDateString();
        return curr !== prev;
    };

    const renderMessage = ({ item, index }: { item: Message; index: number }) => {
        const isOwn = item.sender_id === 'current_user';
        const showDate = shouldShowDate(index);

        return (
            <View>
                {showDate && (
                    <View className="items-center py-3">
                        <Text className="text-gray-400 text-xs bg-gray-100 px-3 py-1 rounded-full">
                            {formatDate(item.created_at)}
                        </Text>
                    </View>
                )}

                <TouchableOpacity
                    className={`flex-row mb-1 px-4 ${isOwn ? 'justify-end' : 'justify-start'}`}
                    onLongPress={() => isOwn && !item.is_deleted && handleDeleteMessage(item.id)}
                    activeOpacity={0.8}
                >
                    {!isOwn && conversation?.type === 'group' && (
                        <View className="w-8 h-8 rounded-full bg-gray-200 items-center justify-center mr-2">
                            <User size={14} color="#9CA3AF" />
                        </View>
                    )}
                    <View className={`max-w-[75%] ${isOwn ? 'items-end' : 'items-start'}`}>
                        {!isOwn && conversation?.type === 'group' && (
                            <Text className="text-xs text-gray-500 mb-1 ml-1">{item.sender?.full_name}</Text>
                        )}
                        <View className={`rounded-2xl px-4 py-2 ${item.is_deleted
                            ? 'bg-gray-100 border border-gray-200'
                            : isOwn
                                ? 'bg-indigo-600'
                                : 'bg-gray-100'
                            }`}>
                            <Text className={`${item.is_deleted
                                ? 'text-gray-400 italic'
                                : isOwn
                                    ? 'text-white'
                                    : 'text-gray-800'
                                }`}>
                                {item.content}
                            </Text>
                        </View>
                        <View className="flex-row items-center mt-0.5 px-1">
                            <Text className="text-xs text-gray-400">{formatTime(item.created_at)}</Text>
                            {isOwn && !item.is_deleted && (
                                <CheckCheck size={14} color={item.read_at ? '#10B981' : '#9CA3AF'} className="ml-1" />
                            )}
                            {item.is_edited && <Text className="text-xs text-gray-400 ml-1">(edited)</Text>}
                        </View>
                    </View>
                </TouchableOpacity>
            </View>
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
        <SafeAreaView className="flex-1 bg-gray-50" edges={['top']}>
            <KeyboardAvoidingView
                className="flex-1"
                behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
            >
                {/* Header */}
                <View className="flex-row items-center px-4 py-3 bg-white border-b border-gray-100">
                    <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                        <ArrowLeft size={24} color="#111827" />
                    </TouchableOpacity>

                    <TouchableOpacity
                        className="flex-1 flex-row items-center ml-2"
                        onPress={() => router.push(`/messages/${id}/settings` as never)}
                    >
                        <View className="w-10 h-10 rounded-full bg-indigo-100 items-center justify-center">
                            {conversation?.type === 'group' ? (
                                <Users size={20} color="#4F46E5" />
                            ) : (
                                <User size={20} color="#4F46E5" />
                            )}
                        </View>
                        <View className="ml-3">
                            <Text className="font-bold text-gray-900">{getConversationName()}</Text>
                            <Text className="text-xs text-gray-500">
                                {conversation?.type === 'group'
                                    ? `${conversation.participants.length} members`
                                    : 'Online'
                                }
                            </Text>
                        </View>
                    </TouchableOpacity>

                    <TouchableOpacity className="p-2">
                        <Phone size={20} color="#6B7280" />
                    </TouchableOpacity>
                    <TouchableOpacity className="p-2">
                        <Video size={20} color="#6B7280" />
                    </TouchableOpacity>
                    <TouchableOpacity
                        className="p-2"
                        onPress={() => router.push(`/messages/${id}/settings` as never)}
                    >
                        <MoreVertical size={20} color="#6B7280" />
                    </TouchableOpacity>
                </View>

                {/* Messages */}
                <FlatList
                    ref={flatListRef}
                    data={messages}
                    renderItem={renderMessage}
                    keyExtractor={(item) => item.id}
                    className="flex-1"
                    contentContainerStyle={{ paddingVertical: 8 }}
                    onContentSizeChange={() => flatListRef.current?.scrollToEnd({ animated: false })}
                    ListEmptyComponent={
                        <View className="flex-1 items-center justify-center py-20">
                            <Text className="text-gray-400">No messages yet</Text>
                            <Text className="text-gray-400 text-sm">Say hello! 👋</Text>
                        </View>
                    }
                />

                {/* Input */}
                <View className="flex-row items-end px-4 py-3 bg-white border-t border-gray-100">
                    <TouchableOpacity className="p-2">
                        <ImageIcon size={22} color="#6B7280" />
                    </TouchableOpacity>
                    <View className="flex-1 bg-gray-100 rounded-2xl mx-2 px-4 py-2 max-h-24">
                        <TextInput
                            className="text-base text-gray-900"
                            placeholder="Message..."
                            placeholderTextColor="#9CA3AF"
                            value={newMessage}
                            onChangeText={setNewMessage}
                            multiline
                        />
                    </View>
                    <TouchableOpacity
                        className={`w-10 h-10 rounded-full items-center justify-center ${newMessage.trim() ? 'bg-indigo-600' : 'bg-gray-200'}`}
                        onPress={handleSend}
                        disabled={!newMessage.trim() || sending}
                    >
                        <Send size={18} color={newMessage.trim() ? '#fff' : '#9CA3AF'} />
                    </TouchableOpacity>
                </View>
            </KeyboardAvoidingView>
        </SafeAreaView>
    );
}
