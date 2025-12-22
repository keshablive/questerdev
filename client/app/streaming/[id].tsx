import React, { useEffect, useState, useRef } from 'react';
import { View, Text, ScrollView, Image, TextInput, TouchableOpacity, KeyboardAvoidingView, Platform, ActivityIndicator } from 'react-native';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useStreaming } from '@/domain/streaming/hooks/useStreaming';
import { Heart, Send, Users, Share2, MoreVertical } from 'lucide-react-native';
import { Video, ResizeMode } from 'expo-av';

export default function StreamPlayerScreen() {
    const { id, type } = useLocalSearchParams(); // type='vod' or undefined (live)
    const router = useRouter();
    const { getStream, currentStream, loading, sendHeartbeat } = useStreaming();
    const [chatMessage, setChatMessage] = useState('');
    const [messages, setMessages] = useState<{ user: string, text: string }[]>([
        { user: "System", text: "Welcome to the chat!" },
        { user: "Alex", text: "Can't wait for this!" },
        { user: "Dev", text: "Go is awesome." }
    ]);
    const heartbeatInterval = useRef<NodeJS.Timeout | null>(null);

    useEffect(() => {
        if (id) {
            getStream(id as string);
        }
        return () => {
            if (heartbeatInterval.current) clearInterval(heartbeatInterval.current);
        };
    }, [id]);

    useEffect(() => {
        // Start heartbeat if live stream
        if (currentStream && currentStream.status === 'live') {
            heartbeatInterval.current = setInterval(() => {
                sendHeartbeat(currentStream.id);
            }, 60000); // Every minute
        }
    }, [currentStream]);

    const handleSend = () => {
        if (!chatMessage.trim()) return;
        setMessages([...messages, { user: "Me", text: chatMessage }]);
        setChatMessage('');
    };

    if (loading || !currentStream) {
        return <View className="flex-1 bg-black justify-center items-center"><ActivityIndicator color="#4F46E5" /></View>;
    }

    const videoSource = type === 'vod'
        ? { uri: 'https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/BigBuckBunny.mp4' } // Mock VOD
        : { uri: currentStream.hls_url || 'https://d23dyxeqlo5psv.cloudfront.net/big_buck_bunny.mp4' }; // Mock Live (HLS usually)

    return (
        <KeyboardAvoidingView
            behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
            className="flex-1 bg-white"
        >
            {/* Video Player Area */}
            <View className="w-full aspect-video bg-black relative">
                <Video
                    style={{ width: '100%', height: '100%' }}
                    source={videoSource}
                    useNativeControls
                    resizeMode={ResizeMode.CONTAIN}
                    isLooping
                    shouldPlay
                />
                <View className="absolute top-4 left-4 flex-row items-center">
                    <TouchableOpacity onPress={() => router.back()} className="bg-black/50 p-2 rounded-full mr-2">
                        <Text className="text-white font-bold">←</Text>
                    </TouchableOpacity>
                </View>
                {currentStream.status === 'live' && (
                    <View className="absolute top-4 right-4 bg-red-600 px-2 py-1 rounded">
                        <Text className="text-white text-xs font-bold">LIVE</Text>
                    </View>
                )}
            </View>

            {/* Stream Info */}
            <View className="p-4 border-b border-gray-100">
                <View className="flex-row justify-between items-start mb-2">
                    <Text className="text-lg font-bold flex-1 mr-2">{currentStream.title}</Text>
                    <TouchableOpacity><MoreVertical size={20} color="gray" /></TouchableOpacity>
                </View>
                <Text className="text-gray-500 mb-3">{currentStream.description}</Text>

                <View className="flex-row items-center justify-between">
                    <View className="flex-row items-center">
                        <View className="w-8 h-8 rounded-full bg-indigo-100 items-center justify-center mr-2">
                            <Text className="text-indigo-600 font-bold">U</Text>
                        </View>
                        <View>
                            <Text className="font-bold text-sm">Streamer</Text>
                            <Text className="text-xs text-gray-500">10K Followers</Text>
                        </View>
                    </View>

                    <View className="flex-row items-center space-x-4">
                        <View className="flex-row items-center mr-4">
                            <Users size={16} color="gray" />
                            <Text className="text-gray-500 ml-1 text-sm">{currentStream.viewer_count}</Text>
                        </View>
                        <TouchableOpacity className="mr-4">
                            <Heart size={20} color="gray" />
                        </TouchableOpacity>
                        <TouchableOpacity>
                            <Share2 size={20} color="gray" />
                        </TouchableOpacity>
                    </View>
                </View>
            </View>

            {/* Chat Area (Mock) */}
            <View className="flex-1 bg-gray-50">
                <View className="p-2 bg-white border-b border-gray-100">
                    <Text className="font-bold text-gray-600">Live Chat</Text>
                </View>
                <ScrollView className="flex-1 p-4" ref={ref => ref?.scrollToEnd({ animated: true })}>
                    {messages.map((msg, idx) => (
                        <View key={idx} className="flex-row mb-2 items-start">
                            <Text className="font-bold text-gray-500 text-xs mr-2 mt-0.5">{msg.user}</Text>
                            <Text className="text-gray-800 text-sm flex-1">{msg.text}</Text>
                        </View>
                    ))}
                </ScrollView>

                {/* Input */}
                <View className="p-4 bg-white border-t border-gray-100 flex-row items-center">
                    <TextInput
                        className="flex-1 bg-gray-100 rounded-full px-4 py-2 mr-2"
                        placeholder="Say something..."
                        value={chatMessage}
                        onChangeText={setChatMessage}
                    />
                    <TouchableOpacity onPress={handleSend} className="bg-indigo-600 p-2 rounded-full">
                        <Send size={20} color="white" />
                    </TouchableOpacity>
                </View>
            </View>
        </KeyboardAvoidingView>
    );
}
