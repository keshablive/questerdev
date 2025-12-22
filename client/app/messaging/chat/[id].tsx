import React, { useEffect, useRef } from 'react';
import { View, Text, FlatList, SafeAreaView, KeyboardAvoidingView, Platform } from 'react-native';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useChatStore } from '@/domain/messaging/logic/chat.store';
import { ChatBubble } from '@/domain/messaging/components/ChatBubble';
import { ChatInput } from '@/domain/messaging/components/ChatInput';

export default function ChatScreen() {
    const { id, name } = useLocalSearchParams();
    const router = useRouter();
    const { messages, fetchMessages, sendMessage, receiveRealtimeMessage } = useChatStore();
    const flatListRef = useRef<FlatList>(null);

    const conversationId = Array.isArray(id) ? id[0] : id;
    const conversationMessages = messages[conversationId] || [];

    useEffect(() => {
        if (conversationId) {
            fetchMessages(conversationId);
            // In real implementation, setup socket listener here or in global layout
            // For demo, we rely on store's global listener which might be hooked up in _layout
        }
    }, [conversationId]);

    const handleSend = async (text: string) => {
        if (conversationId) {
            await sendMessage(conversationId, text);
            // Scroll to top (inverted) or bottom? 
            // Assuming standard chat is inverted list or auto-scroll.
        }
    };

    return (
        <SafeAreaView className="flex-1 bg-white">
            {/* Header */}
            <View className="flex-row items-center p-4 border-b border-gray-100">
                <Text onPress={() => router.back()} className="text-primary-600 mr-4 font-medium">Back</Text>
                <Text className="text-lg font-bold text-gray-900">{name || 'Chat'}</Text>
            </View>

            <KeyboardAvoidingView
                behavior={Platform.OS === 'ios' ? 'padding' : undefined}
                className="flex-1"
                keyboardVerticalOffset={Platform.OS === 'ios' ? 90 : 0}
            >
                <FlatList
                    ref={flatListRef}
                    data={conversationMessages}
                    keyExtractor={(item) => item.id}
                    renderItem={({ item }) => (
                        <ChatBubble message={item} isMe={item.sender_id === 'me'} /> // 'me' logic depends on auth state
                    )}
                    contentContainerStyle={{ padding: 16 }}
                    inverted // Standard chat view
                    ListEmptyComponent={
                        <View className="flex-1 justify-center items-center mt-10">
                            <Text className="text-gray-400">No messages yet. Say hi!</Text>
                        </View>
                    }
                />

                <ChatInput onSend={handleSend} />
            </KeyboardAvoidingView>
        </SafeAreaView>
    );
}
