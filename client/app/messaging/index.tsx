import React, { useEffect } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, SafeAreaView } from 'react-native';
import { useRouter } from 'expo-router';
import { useChatStore } from '@/domain/messaging/logic/chat.store';

export default function ConversationsScreen() {
    const router = useRouter();
    const { conversations, fetchConversations, setActiveConversation } = useChatStore();

    useEffect(() => {
        fetchConversations();
    }, []);

    const handlePress = (id: string, name: string) => {
        setActiveConversation(id);
        router.push({ pathname: '/messaging/chat/[id]', params: { id, name } });
    };

    return (
        <SafeAreaView className="flex-1 bg-white">
            <View className="p-4 border-b border-gray-100">
                <Text className="text-2xl font-bold text-gray-900">Messages</Text>
            </View>

            <FlatList
                data={conversations}
                keyExtractor={(item) => item.id}
                renderItem={({ item }) => (
                    <TouchableOpacity
                        onPress={() => handlePress(item.id, item.name || 'Chat')}
                        className="flex-row items-center p-4 border-b border-gray-50 bg-white active:bg-gray-50"
                    >
                        <Image
                            source={{ uri: item.image_url || 'https://via.placeholder.com/50' }}
                            className="w-12 h-12 rounded-full bg-gray-200"
                        />

                        <View className="flex-1 ml-4">
                            <View className="flex-row justify-between">
                                <Text className="font-semibold text-gray-900 text-base">
                                    {item.name || 'User'}
                                </Text>
                                {item.last_message_at && (
                                    <Text className="text-xs text-gray-400">
                                        {new Date(item.last_message_at).toLocaleDateString()}
                                    </Text>
                                )}
                            </View>

                            <Text className="text-gray-500 mt-1" numberOfLines={1}>
                                {item.recent_message?.content || 'No messages yet'}
                            </Text>
                        </View>
                    </TouchableOpacity>
                )}
            />
        </SafeAreaView>
    );
}
