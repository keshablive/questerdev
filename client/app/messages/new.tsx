import React, { useState, useEffect } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, TextInput, ActivityIndicator, Alert } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Search, User, Users, Check, X } from 'lucide-react-native';
import { messagingService } from '@/domain/messaging/logic/messaging.service';
import { UserInfo } from '@/domain/messaging/types/messaging';

// Mock user search - in production, this would be an API call
const mockUsers: UserInfo[] = [
    { id: '1', full_name: 'John Smith', avatar_url: undefined, is_online: true },
    { id: '2', full_name: 'Jane Doe', avatar_url: undefined, is_online: false },
    { id: '3', full_name: 'Bob Wilson', avatar_url: undefined, is_online: true },
    { id: '4', full_name: 'Alice Brown', avatar_url: undefined, is_online: false },
];

type TabType = 'direct' | 'group';

export default function NewChatScreen() {
    const router = useRouter();
    const [tab, setTab] = useState<TabType>('direct');
    const [search, setSearch] = useState('');
    const [users, setUsers] = useState<UserInfo[]>([]);
    const [selectedUsers, setSelectedUsers] = useState<UserInfo[]>([]);
    const [groupName, setGroupName] = useState('');
    const [loading, setLoading] = useState(false);
    const [creating, setCreating] = useState(false);

    useEffect(() => {
        // Simulate search
        const timer = setTimeout(() => {
            const filtered = mockUsers.filter(u =>
                u.full_name.toLowerCase().includes(search.toLowerCase())
            );
            setUsers(filtered);
        }, 300);
        return () => clearTimeout(timer);
    }, [search]);

    const handleSelectUser = (user: UserInfo) => {
        if (tab === 'direct') {
            // Start direct message immediately
            handleCreateDirect(user);
        } else {
            // Toggle selection for group
            if (selectedUsers.find(u => u.id === user.id)) {
                setSelectedUsers(prev => prev.filter(u => u.id !== user.id));
            } else {
                setSelectedUsers(prev => [...prev, user]);
            }
        }
    };

    const handleCreateDirect = async (user: UserInfo) => {
        setCreating(true);
        try {
            const conversation = await messagingService.createDirectConversation({ user_id: user.id });
            router.replace(`/messages/${conversation.id}` as never);
        } catch (error) {
            Alert.alert('Error', 'Failed to start conversation');
        } finally {
            setCreating(false);
        }
    };

    const handleCreateGroup = async () => {
        if (selectedUsers.length < 2) {
            Alert.alert('Not Enough Members', 'Please select at least 2 members for a group');
            return;
        }
        if (!groupName.trim()) {
            Alert.alert('Group Name Required', 'Please enter a name for the group');
            return;
        }

        setCreating(true);
        try {
            const conversation = await messagingService.createGroupConversation({
                name: groupName.trim(),
                participant_ids: selectedUsers.map(u => u.id),
            });
            router.replace(`/messages/${conversation.id}` as never);
        } catch (error) {
            Alert.alert('Error', 'Failed to create group');
        } finally {
            setCreating(false);
        }
    };

    const renderUser = ({ item }: { item: UserInfo }) => {
        const isSelected = selectedUsers.find(u => u.id === item.id);

        return (
            <TouchableOpacity
                className={`flex-row items-center px-4 py-3 ${isSelected ? 'bg-indigo-50' : ''}`}
                onPress={() => handleSelectUser(item)}
                disabled={creating}
            >
                <View className="relative">
                    {item.avatar_url ? (
                        <Image source={{ uri: item.avatar_url }} className="w-12 h-12 rounded-full" />
                    ) : (
                        <View className="w-12 h-12 rounded-full bg-indigo-100 items-center justify-center">
                            <Text className="text-indigo-600 font-bold">
                                {item.full_name.split(' ').map(n => n[0]).join('').substring(0, 2)}
                            </Text>
                        </View>
                    )}
                    {item.is_online && (
                        <View className="absolute bottom-0 right-0 w-3 h-3 bg-green-500 rounded-full border-2 border-white" />
                    )}
                </View>
                <View className="flex-1 ml-3">
                    <Text className="font-medium text-gray-900">{item.full_name}</Text>
                    <Text className="text-gray-500 text-sm">{item.is_online ? 'Online' : 'Offline'}</Text>
                </View>
                {tab === 'group' && (
                    <View className={`w-6 h-6 rounded-full border-2 items-center justify-center ${isSelected ? 'bg-indigo-600 border-indigo-600' : 'border-gray-300'}`}>
                        {isSelected && <Check size={14} color="#fff" />}
                    </View>
                )}
            </TouchableOpacity>
        );
    };

    return (
        <SafeAreaView className="flex-1 bg-white">
            {/* Header */}
            <View className="flex-row items-center px-4 py-3 border-b border-gray-100">
                <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                    <ArrowLeft size={24} color="#111827" />
                </TouchableOpacity>
                <Text className="flex-1 text-lg font-bold text-gray-900 ml-2">New Message</Text>
            </View>

            {/* Tabs */}
            <View className="flex-row px-4 py-2 border-b border-gray-100">
                <TouchableOpacity
                    className={`flex-1 py-2 items-center rounded-full mr-2 ${tab === 'direct' ? 'bg-indigo-600' : 'bg-gray-100'}`}
                    onPress={() => { setTab('direct'); setSelectedUsers([]); }}
                >
                    <Text className={tab === 'direct' ? 'text-white font-medium' : 'text-gray-600'}>Direct Message</Text>
                </TouchableOpacity>
                <TouchableOpacity
                    className={`flex-1 py-2 items-center rounded-full ml-2 ${tab === 'group' ? 'bg-indigo-600' : 'bg-gray-100'}`}
                    onPress={() => setTab('group')}
                >
                    <Text className={tab === 'group' ? 'text-white font-medium' : 'text-gray-600'}>New Group</Text>
                </TouchableOpacity>
            </View>

            {/* Group Name Input */}
            {tab === 'group' && (
                <View className="px-4 py-3 border-b border-gray-100">
                    <TextInput
                        className="bg-gray-100 rounded-xl px-4 py-3 text-base"
                        placeholder="Group name"
                        placeholderTextColor="#9CA3AF"
                        value={groupName}
                        onChangeText={setGroupName}
                    />
                </View>
            )}

            {/* Selected Users (for group) */}
            {tab === 'group' && selectedUsers.length > 0 && (
                <View className="px-4 py-3 border-b border-gray-100">
                    <View className="flex-row flex-wrap">
                        {selectedUsers.map(user => (
                            <View key={user.id} className="flex-row items-center bg-indigo-100 rounded-full px-3 py-1 mr-2 mb-2">
                                <Text className="text-indigo-700">{user.full_name}</Text>
                                <TouchableOpacity
                                    className="ml-1"
                                    onPress={() => setSelectedUsers(prev => prev.filter(u => u.id !== user.id))}
                                >
                                    <X size={14} color="#4F46E5" />
                                </TouchableOpacity>
                            </View>
                        ))}
                    </View>
                </View>
            )}

            {/* Search */}
            <View className="px-4 py-3 border-b border-gray-100">
                <View className="flex-row items-center bg-gray-100 rounded-xl px-4 py-2">
                    <Search size={18} color="#9CA3AF" />
                    <TextInput
                        className="flex-1 ml-3 text-base text-gray-900"
                        placeholder="Search people..."
                        placeholderTextColor="#9CA3AF"
                        value={search}
                        onChangeText={setSearch}
                    />
                </View>
            </View>

            {/* Users List */}
            <FlatList
                data={users}
                renderItem={renderUser}
                keyExtractor={(item) => item.id}
                ItemSeparatorComponent={() => <View className="h-px bg-gray-100 ml-20" />}
                ListEmptyComponent={
                    <View className="items-center py-20">
                        <User size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4">No users found</Text>
                    </View>
                }
            />

            {/* Create Group Button */}
            {tab === 'group' && selectedUsers.length >= 2 && (
                <View className="p-4 border-t border-gray-100">
                    <TouchableOpacity
                        className="bg-indigo-600 py-4 rounded-xl items-center"
                        onPress={handleCreateGroup}
                        disabled={creating}
                    >
                        {creating ? (
                            <ActivityIndicator color="#fff" />
                        ) : (
                            <Text className="text-white font-bold">Create Group ({selectedUsers.length} members)</Text>
                        )}
                    </TouchableOpacity>
                </View>
            )}

            {creating && tab === 'direct' && (
                <View className="absolute inset-0 bg-black/30 items-center justify-center">
                    <ActivityIndicator size="large" color="#fff" />
                </View>
            )}
        </SafeAreaView>
    );
}
