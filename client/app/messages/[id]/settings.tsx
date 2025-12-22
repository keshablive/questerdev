import React, { useState, useEffect } from 'react';
import { View, Text, ScrollView, TouchableOpacity, Image, ActivityIndicator, Alert, Switch } from 'react-native';
import { useRouter, useLocalSearchParams } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, User, Users, Bell, BellOff, Trash2, LogOut, UserPlus, Search, Shield, Flag, ChevronRight } from 'lucide-react-native';
import { messagingService } from '@/domain/messaging/logic/messaging.service';
import { Conversation, Participant } from '@/domain/messaging/types/messaging';

export default function ChatSettingsScreen() {
    const router = useRouter();
    const { id } = useLocalSearchParams<{ id: string }>();
    const [conversation, setConversation] = useState<Conversation | null>(null);
    const [loading, setLoading] = useState(true);
    const [muted, setMuted] = useState(false);

    useEffect(() => {
        if (id) fetchConversation();
    }, [id]);

    const fetchConversation = async () => {
        try {
            const data = await messagingService.getConversation(id!);
            setConversation(data);
        } catch (error) {
            console.error('Failed to fetch conversation:', error);
        } finally {
            setLoading(false);
        }
    };

    const getConversationName = (): string => {
        if (!conversation) return '';
        if (conversation.type === 'group') return conversation.name || 'Group Chat';
        const other = conversation.participants.find(p => p.user?.id !== 'current_user');
        return other?.user?.full_name || 'Unknown';
    };

    const handleLeaveGroup = () => {
        Alert.alert(
            'Leave Group',
            'Are you sure you want to leave this group?',
            [
                { text: 'Cancel', style: 'cancel' },
                {
                    text: 'Leave',
                    style: 'destructive',
                    onPress: async () => {
                        try {
                            // await messagingService.leaveGroup(id!);
                            router.replace('/messages' as never);
                        } catch (error) {
                            Alert.alert('Error', 'Failed to leave group');
                        }
                    }
                }
            ]
        );
    };

    const handleBlockUser = () => {
        if (!conversation || conversation.type !== 'direct') return;
        const other = conversation.participants.find(p => p.user?.id !== 'current_user');
        if (!other) return;

        Alert.alert(
            'Block User',
            `Are you sure you want to block ${other.user?.full_name}?`,
            [
                { text: 'Cancel', style: 'cancel' },
                {
                    text: 'Block',
                    style: 'destructive',
                    onPress: async () => {
                        try {
                            await messagingService.blockUser(other.user_id);
                            Alert.alert('Blocked', 'User has been blocked');
                            router.back();
                        } catch (error) {
                            Alert.alert('Error', 'Failed to block user');
                        }
                    }
                }
            ]
        );
    };

    const handleDeleteConversation = () => {
        Alert.alert(
            'Delete Conversation',
            'This will delete all messages. This action cannot be undone.',
            [
                { text: 'Cancel', style: 'cancel' },
                {
                    text: 'Delete',
                    style: 'destructive',
                    onPress: () => {
                        // In production: await messagingService.deleteConversation(id!);
                        router.replace('/messages' as never);
                    }
                }
            ]
        );
    };

    const renderParticipant = (participant: Participant, index: number) => {
        const isAdmin = participant.is_admin;
        const user = participant.user;

        return (
            <TouchableOpacity
                key={participant.user_id || index}
                className="flex-row items-center py-3"
            >
                <View className="relative">
                    {user?.avatar_url ? (
                        <Image source={{ uri: user.avatar_url }} className="w-10 h-10 rounded-full" />
                    ) : (
                        <View className="w-10 h-10 rounded-full bg-indigo-100 items-center justify-center">
                            <User size={18} color="#4F46E5" />
                        </View>
                    )}
                    {user?.is_online && (
                        <View className="absolute bottom-0 right-0 w-3 h-3 bg-green-500 rounded-full border-2 border-white" />
                    )}
                </View>
                <View className="flex-1 ml-3">
                    <Text className="font-medium text-gray-900">{user?.full_name || 'Unknown'}</Text>
                    {isAdmin && <Text className="text-xs text-indigo-600">Admin</Text>}
                </View>
                <ChevronRight size={18} color="#9CA3AF" />
            </TouchableOpacity>
        );
    };

    if (loading) {
        return (
            <SafeAreaView className="flex-1 bg-gray-50 items-center justify-center">
                <ActivityIndicator size="large" color="#4F46E5" />
            </SafeAreaView>
        );
    }

    const isGroup = conversation?.type === 'group';

    return (
        <SafeAreaView className="flex-1 bg-gray-50">
            {/* Header */}
            <View className="flex-row items-center px-4 py-3 bg-white border-b border-gray-100">
                <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                    <ArrowLeft size={24} color="#111827" />
                </TouchableOpacity>
                <Text className="flex-1 text-lg font-bold text-gray-900 ml-2">
                    {isGroup ? 'Group Info' : 'Chat Info'}
                </Text>
            </View>

            <ScrollView className="flex-1">
                {/* Profile / Group Info */}
                <View className="bg-white px-4 py-6 items-center border-b border-gray-100">
                    <View className={`w-20 h-20 rounded-full items-center justify-center ${isGroup ? 'bg-purple-100' : 'bg-indigo-100'}`}>
                        {isGroup ? (
                            <Users size={40} color="#8B5CF6" />
                        ) : (
                            <User size={40} color="#4F46E5" />
                        )}
                    </View>
                    <Text className="text-xl font-bold text-gray-900 mt-3">{getConversationName()}</Text>
                    {isGroup && (
                        <Text className="text-gray-500 mt-1">{conversation?.participants.length} members</Text>
                    )}
                </View>

                {/* Actions */}
                <View className="bg-white mt-2">
                    <TouchableOpacity className="flex-row items-center px-4 py-4 border-b border-gray-100">
                        <Search size={20} color="#6B7280" />
                        <Text className="flex-1 ml-3 text-gray-900">Search in Conversation</Text>
                        <ChevronRight size={18} color="#9CA3AF" />
                    </TouchableOpacity>

                    <View className="flex-row items-center px-4 py-4 border-b border-gray-100">
                        {muted ? <BellOff size={20} color="#6B7280" /> : <Bell size={20} color="#6B7280" />}
                        <Text className="flex-1 ml-3 text-gray-900">Mute Notifications</Text>
                        <Switch
                            value={muted}
                            onValueChange={setMuted}
                            trackColor={{ false: '#E5E7EB', true: '#C7D2FE' }}
                            thumbColor={muted ? '#4F46E5' : '#F3F4F6'}
                        />
                    </View>
                </View>

                {/* Group Members */}
                {isGroup && (
                    <View className="bg-white mt-2 px-4">
                        <View className="flex-row items-center justify-between py-4 border-b border-gray-100">
                            <Text className="font-bold text-gray-900">Members ({conversation?.participants.length})</Text>
                            <TouchableOpacity className="flex-row items-center">
                                <UserPlus size={18} color="#4F46E5" />
                                <Text className="text-indigo-600 font-medium ml-1">Add</Text>
                            </TouchableOpacity>
                        </View>
                        {conversation?.participants.map(renderParticipant)}
                    </View>
                )}

                {/* Danger Zone */}
                <View className="bg-white mt-2">
                    {!isGroup && (
                        <TouchableOpacity
                            className="flex-row items-center px-4 py-4 border-b border-gray-100"
                            onPress={handleBlockUser}
                        >
                            <Shield size={20} color="#EF4444" />
                            <Text className="flex-1 ml-3 text-red-600">Block User</Text>
                        </TouchableOpacity>
                    )}

                    <TouchableOpacity
                        className="flex-row items-center px-4 py-4 border-b border-gray-100"
                    >
                        <Flag size={20} color="#F59E0B" />
                        <Text className="flex-1 ml-3 text-amber-600">Report</Text>
                    </TouchableOpacity>

                    {isGroup && (
                        <TouchableOpacity
                            className="flex-row items-center px-4 py-4 border-b border-gray-100"
                            onPress={handleLeaveGroup}
                        >
                            <LogOut size={20} color="#EF4444" />
                            <Text className="flex-1 ml-3 text-red-600">Leave Group</Text>
                        </TouchableOpacity>
                    )}

                    <TouchableOpacity
                        className="flex-row items-center px-4 py-4"
                        onPress={handleDeleteConversation}
                    >
                        <Trash2 size={20} color="#EF4444" />
                        <Text className="flex-1 ml-3 text-red-600">Delete Conversation</Text>
                    </TouchableOpacity>
                </View>

                <View className="h-8" />
            </ScrollView>
        </SafeAreaView>
    );
}
