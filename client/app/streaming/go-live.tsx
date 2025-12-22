import React, { useState, useEffect } from 'react';
import { View, Text, TextInput, TouchableOpacity, ScrollView, Alert, ActivityIndicator } from 'react-native';
import { useRouter } from 'expo-router';
import { useStreaming } from '@/domain/streaming/hooks/useStreaming';
import { Copy } from 'lucide-react-native';
import * as Clipboard from 'expo-clipboard';

export default function GoLiveScreen() {
    const router = useRouter();
    const { streamer, loading, checkStreamerStatus, applyAsStreamer, createStream } = useStreaming();

    // Application State
    const [bio, setBio] = useState('');

    // Stream Setup State
    const [title, setTitle] = useState('');
    const [description, setDescription] = useState('');
    const [createdStream, setCreatedStream] = useState<any>(null);

    useEffect(() => {
        checkStreamerStatus();
    }, []);

    const handleApply = async () => {
        if (!bio.trim()) return Alert.alert("Required", "Please enter a bio");
        await applyAsStreamer({ bio });
    };

    const handleCreateStream = async () => {
        if (!title.trim()) return Alert.alert("Required", "Title is required");
        try {
            const res = await createStream({ title, description });
            setCreatedStream(res);
        } catch (e) {
            // handled in hook
        }
    };

    const copyToClipboard = async (text: string) => {
        await Clipboard.setStringAsync(text);
        Alert.alert("Copied", "Text copied to clipboard");
    };

    if (loading && !streamer) {
        return <View className="flex-1 justify-center items-center"><ActivityIndicator size="large" color="#4F46E5" /></View>;
    }

    // 1. Not a Streamer -> Apply Form
    if (!streamer || streamer.status === 'rejected') {
        return (
            <View className="flex-1 bg-white p-6">
                <Text className="text-2xl font-bold text-gray-900 mb-2">Become a Streamer</Text>
                <Text className="text-gray-500 mb-8">Share your gameplay, coding sessions, or creative work with the Quester community.</Text>

                <Text className="font-semibold mb-2">Bio / Introduction</Text>
                <TextInput
                    className="bg-gray-50 p-4 rounded-xl border border-gray-200 h-32 mb-6"
                    multiline
                    placeholder="Tell us what you want to stream..."
                    value={bio}
                    onChangeText={setBio}
                    textAlignVertical="top"
                />

                <TouchableOpacity
                    className="bg-indigo-600 py-4 rounded-xl items-center"
                    onPress={handleApply}
                    disabled={loading}
                >
                    {loading ? <ActivityIndicator color="white" /> : <Text className="text-white font-bold text-lg">Submit Application</Text>}
                </TouchableOpacity>
            </View>
        );
    }

    // 2. Pending Approval
    if (streamer.status === 'pending') {
        return (
            <View className="flex-1 bg-white justify-center items-center p-6">
                <View className="bg-yellow-100 p-6 rounded-full mb-6">
                    <Text className="text-4xl">⏳</Text>
                </View>
                <Text className="text-2xl font-bold text-center mb-2">Application Pending</Text>
                <Text className="text-gray-500 text-center">Our team is reviewing your application. Please check back later.</Text>
            </View>
        );
    }

    // 3. Approved -> Stream Dashboard
    return (
        <ScrollView className="flex-1 bg-white p-6">
            <Text className="text-2xl font-bold text-gray-900 mb-6">Stream Dashboard</Text>

            {!createdStream ? (
                <View>
                    <Text className="text-lg font-semibold mb-4">Setup New Stream</Text>

                    <Text className="font-medium mb-1 text-gray-600">Stream Title</Text>
                    <TextInput
                        className="bg-gray-50 p-3 rounded-lg border border-gray-200 mb-4"
                        placeholder="e.g. Saturday Night Rank Push"
                        value={title}
                        onChangeText={setTitle}
                    />

                    <Text className="font-medium mb-1 text-gray-600">Description</Text>
                    <TextInput
                        className="bg-gray-50 p-3 rounded-lg border border-gray-200 mb-6 h-24"
                        multiline
                        placeholder="What are you streaming today?"
                        textAlignVertical="top"
                        value={description}
                        onChangeText={setDescription}
                    />

                    <TouchableOpacity
                        className="bg-indigo-600 py-4 rounded-xl items-center"
                        onPress={handleCreateStream}
                        disabled={loading}
                    >
                        {loading ? <ActivityIndicator color="white" /> : <Text className="text-white font-bold text-lg">Create Stream Key</Text>}
                    </TouchableOpacity>
                </View>
            ) : (
                <View className="bg-indigo-50 border border-indigo-100 p-6 rounded-xl">
                    <Text className="text-xl font-bold text-indigo-900 mb-4">Stream Ready 🎥</Text>
                    <Text className="text-indigo-700 mb-6">Use these details in OBS or your streaming software.</Text>

                    <View className="mb-4">
                        <Text className="text-xs font-bold text-indigo-400 uppercase mb-1">RTMP Server URL</Text>
                        <TouchableOpacity
                            className="bg-white p-3 rounded-lg border border-indigo-100 flex-row justify-between items-center"
                            onPress={() => copyToClipboard(createdStream.rtmp_url.split('/' + createdStream.stream_key)[0])}
                        >
                            {/* Hack: Backend returns full RTMP URL, but OBS usually needs Server + Key separate. */}
                            <Text className="text-gray-800 font-mono text-xs flex-1" numberOfLines={1}>
                                {createdStream.rtmp_url.replace('/' + createdStream.stream_key, '')}
                            </Text>
                            <Copy size={16} color="#4F46E5" />
                        </TouchableOpacity>
                    </View>

                    <View className="mb-6">
                        <Text className="text-xs font-bold text-indigo-400 uppercase mb-1">Stream Key</Text>
                        <TouchableOpacity
                            className="bg-white p-3 rounded-lg border border-indigo-100 flex-row justify-between items-center"
                            onPress={() => copyToClipboard(createdStream.stream_key)}
                        >
                            <Text className="text-gray-800 font-mono text-sm font-bold secure hidden">{createdStream.stream_key}</Text>
                            <Copy size={16} color="#4F46E5" />
                        </TouchableOpacity>
                        <Text className="text-xs text-red-500 mt-1">Do not share this key with anyone.</Text>
                    </View>

                    <TouchableOpacity
                        className="bg-white border border-indigo-200 py-3 rounded-xl items-center mb-3"
                        onPress={() => router.replace(`/streaming/${createdStream.data.id}`)}
                    >
                        <Text className="text-indigo-600 font-bold">Go to Stream Page</Text>
                    </TouchableOpacity>

                    <TouchableOpacity
                        className="items-center py-2"
                        onPress={() => setCreatedStream(null)}
                    >
                        <Text className="text-indigo-400 font-medium">Reset / New Stream</Text>
                    </TouchableOpacity>
                </View>
            )}
        </ScrollView>
    );
}
