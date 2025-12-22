import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, ScrollView, TouchableOpacity, Switch, ActivityIndicator, RefreshControl, Alert } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Bell, BellOff, MessageSquare, Mail, Smartphone, Volume2 } from 'lucide-react-native';
import { notificationService, NotificationPreferences } from '@/core/services/notification.service';
import { usePushNotifications } from '@/core/hooks/usePushNotifications';

export default function NotificationSettingsScreen() {
    const router = useRouter();
    const { expoPushToken, registerForPushNotifications, unregisterDevice } = usePushNotifications();
    const [preferences, setPreferences] = useState<NotificationPreferences | null>(null);
    const [loading, setLoading] = useState(true);
    const [saving, setSaving] = useState(false);

    const fetchPreferences = useCallback(async () => {
        try {
            const prefs = await notificationService.getPreferences();
            setPreferences(prefs);
        } catch (error) {
            console.error('Failed to fetch preferences:', error);
        } finally {
            setLoading(false);
        }
    }, []);

    useEffect(() => {
        fetchPreferences();
    }, []);

    const updatePreference = async (key: keyof NotificationPreferences, value: boolean) => {
        if (!preferences) return;

        // Optimistic update
        setPreferences({ ...preferences, [key]: value });
        setSaving(true);

        try {
            const updated = await notificationService.updatePreferences({ [key]: value });
            setPreferences(updated);

            // Handle push token registration/unregistration
            if (key === 'push_enabled') {
                if (value) {
                    await registerForPushNotifications();
                } else {
                    await unregisterDevice();
                }
            }
        } catch (error) {
            // Revert on error
            setPreferences({ ...preferences, [key]: !value });
            Alert.alert('Error', 'Failed to update preference');
        } finally {
            setSaving(false);
        }
    };

    const PreferenceToggle = ({
        title,
        description,
        icon: Icon,
        iconColor,
        value,
        onValueChange,
        disabled = false
    }: {
        title: string;
        description: string;
        icon: React.ElementType;
        iconColor: string;
        value: boolean;
        onValueChange: (value: boolean) => void;
        disabled?: boolean;
    }) => (
        <View className="flex-row items-center py-4 px-4 bg-white border-b border-gray-100">
            <View className={`w-10 h-10 rounded-full items-center justify-center mr-3`} style={{ backgroundColor: iconColor + '20' }}>
                <Icon size={20} color={iconColor} />
            </View>
            <View className="flex-1 mr-3">
                <Text className="text-base font-medium text-gray-900">{title}</Text>
                <Text className="text-sm text-gray-500">{description}</Text>
            </View>
            <Switch
                value={value}
                onValueChange={onValueChange}
                disabled={disabled}
                trackColor={{ false: '#D1D5DB', true: '#4F46E5' }}
                thumbColor="#fff"
            />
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
                    <Text className="text-xl font-bold text-gray-900">Notification Settings</Text>
                </View>
                {saving && <ActivityIndicator size="small" color="#4F46E5" />}
            </View>

            <ScrollView
                className="flex-1"
                refreshControl={
                    <RefreshControl refreshing={loading} onRefresh={fetchPreferences} />
                }
            >
                {/* Push Token Status */}
                {expoPushToken && (
                    <View className="mx-4 mt-4 p-3 bg-green-50 rounded-xl border border-green-200">
                        <View className="flex-row items-center">
                            <Smartphone size={16} color="#16A34A" />
                            <Text className="text-green-700 text-sm ml-2 font-medium">Push notifications active</Text>
                        </View>
                        <Text className="text-green-600 text-xs mt-1 font-mono" numberOfLines={1}>
                            Token: {expoPushToken.slice(0, 30)}...
                        </Text>
                    </View>
                )}

                {/* Notification Channels */}
                <View className="mt-4">
                    <Text className="px-4 py-2 text-sm font-semibold text-gray-500 uppercase">Notification Channels</Text>

                    <PreferenceToggle
                        title="Push Notifications"
                        description="Receive alerts on your device"
                        icon={Bell}
                        iconColor="#4F46E5"
                        value={preferences?.push_enabled ?? true}
                        onValueChange={(v) => updatePreference('push_enabled', v)}
                    />

                    <PreferenceToggle
                        title="In-App Notifications"
                        description="Show notifications inside the app"
                        icon={MessageSquare}
                        iconColor="#0EA5E9"
                        value={preferences?.in_app_enabled ?? true}
                        onValueChange={(v) => updatePreference('in_app_enabled', v)}
                    />

                    <PreferenceToggle
                        title="Email Notifications"
                        description="Receive important updates via email"
                        icon={Mail}
                        iconColor="#EAB308"
                        value={preferences?.email_enabled ?? true}
                        onValueChange={(v) => updatePreference('email_enabled', v)}
                    />
                </View>

                {/* In-App Behavior */}
                <View className="mt-4">
                    <Text className="px-4 py-2 text-sm font-semibold text-gray-500 uppercase">In-App Behavior</Text>

                    <PreferenceToggle
                        title="Toast Notifications"
                        description="Show popup alerts for achievements"
                        icon={Volume2}
                        iconColor="#10B981"
                        value={preferences?.toast_enabled ?? true}
                        onValueChange={(v) => updatePreference('toast_enabled', v)}
                    />
                </View>

                {/* Legend */}
                <View className="mx-4 mt-6 p-4 bg-gray-100 rounded-xl">
                    <Text className="text-sm font-semibold text-gray-700 mb-2">Notification Types</Text>
                    <View className="space-y-1">
                        <Text className="text-sm text-gray-600">📦 Low stock alerts (sellers)</Text>
                        <Text className="text-sm text-gray-600">🛒 New order notifications</Text>
                        <Text className="text-sm text-gray-600">🏆 Achievement unlocks</Text>
                        <Text className="text-sm text-gray-600">📈 Level-up rewards</Text>
                        <Text className="text-sm text-gray-600">💬 New messages</Text>
                    </View>
                </View>

                <View className="h-8" />
            </ScrollView>
        </SafeAreaView>
    );
}
