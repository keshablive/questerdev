import React, { useEffect, useState } from 'react';
import { View, Text, FlatList, TouchableOpacity, ActivityIndicator, Alert } from 'react-native';
import { useRouter } from 'expo-router';
import { ArrowLeft, UserX, Unlock } from 'lucide-react-native';
import { messagingService } from '@/domain/messaging/logic/messaging.service';

interface BlockedUser {
    user_id: string;
    blocked_at: string;
}

export default function BlockedUsersScreen() {
    const router = useRouter();
    const [blockedUsers, setBlockedUsers] = useState<BlockedUser[]>([]);
    const [loading, setLoading] = useState(true);
    const [unblocking, setUnblocking] = useState<string | null>(null);

    useEffect(() => {
        fetchBlockedUsers();
    }, []);

    const fetchBlockedUsers = async () => {
        setLoading(true);
        try {
            const users = await messagingService.getBlockedUsers();
            setBlockedUsers(users);
        } catch (error) {
            console.error('Failed to fetch blocked users:', error);
        } finally {
            setLoading(false);
        }
    };

    const handleUnblock = async (userId: string) => {
        Alert.alert(
            'Unblock User',
            'Are you sure you want to unblock this user? They will be able to message you again.',
            [
                { text: 'Cancel', style: 'cancel' },
                {
                    text: 'Unblock',
                    onPress: async () => {
                        setUnblocking(userId);
                        try {
                            await messagingService.unblockUser(userId);
                            setBlockedUsers(prev => prev.filter(u => u.user_id !== userId));
                        } catch (error) {
                            Alert.alert('Error', 'Failed to unblock user');
                        } finally {
                            setUnblocking(null);
                        }
                    }
                }
            ]
        );
    };

    const renderBlockedUser = ({ item }: { item: BlockedUser }) => (
        <View className="flex-row items-center p-4 border-b border-gray-100 bg-white">
            <View className="w-12 h-12 rounded-full bg-red-100 items-center justify-center mr-4">
                <UserX size={24} color="#EF4444" />
            </View>
            <View className="flex-1">
                <Text className="text-gray-800 font-semibold">User {item.user_id.slice(0, 8)}</Text>
                <Text className="text-gray-400 text-xs">
                    Blocked on {new Date(item.blocked_at).toLocaleDateString()}
                </Text>
            </View>
            <TouchableOpacity
                className="bg-gray-100 px-4 py-2 rounded-full flex-row items-center"
                onPress={() => handleUnblock(item.user_id)}
                disabled={unblocking === item.user_id}
            >
                {unblocking === item.user_id ? (
                    <ActivityIndicator size="small" color="#374151" />
                ) : (
                    <>
                        <Unlock size={16} color="#374151" />
                        <Text className="text-gray-700 ml-2 font-medium">Unblock</Text>
                    </>
                )}
            </TouchableOpacity>
        </View>
    );

    return (
        <View className="flex-1 bg-gray-50">
            {/* Header */}
            <View className="bg-white p-4 border-b border-gray-100 flex-row items-center">
                <TouchableOpacity onPress={() => router.back()} className="mr-4">
                    <ArrowLeft size={24} color="#374151" />
                </TouchableOpacity>
                <Text className="text-xl font-bold text-gray-900">Blocked Users</Text>
            </View>

            {/* Content */}
            {loading ? (
                <View className="flex-1 items-center justify-center">
                    <ActivityIndicator size="large" color="#4F46E5" />
                </View>
            ) : blockedUsers.length === 0 ? (
                <View className="flex-1 items-center justify-center p-8">
                    <UserX size={48} color="#D1D5DB" />
                    <Text className="text-gray-400 mt-4 text-lg text-center">No blocked users</Text>
                    <Text className="text-gray-400 text-sm text-center mt-1">
                        Users you block won't be able to message you
                    </Text>
                </View>
            ) : (
                <FlatList
                    data={blockedUsers}
                    renderItem={renderBlockedUser}
                    keyExtractor={(item) => item.user_id}
                    contentContainerStyle={{ paddingBottom: 20 }}
                />
            )}
        </View>
    );
}
