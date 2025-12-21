import React from 'react';
import { View, ScrollView, TouchableOpacity, RefreshControl } from 'react-native';
import { Shield } from 'lucide-react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Text } from '@/core/ui/Text';
import { Button } from '@/core/ui/Button';
import { useQuests } from '@/domain/quest/hooks/useQuest';
import { QuestCard } from '@/domain/quest/components';

export default function QuestListScreen() {
    const router = useRouter();
    const { quests, loading, error, refetch } = useQuests();

    const handlePress = (questId: string) => {
        router.push(`/quests/${questId}`);
    };

    if (loading && quests.length === 0) {
        return (
            <SafeAreaView className="flex-1 bg-background p-4 flex items-center justify-center">
                <Text>Loading quests...</Text>
            </SafeAreaView>
        );
    }

    if (error) {
        return (
            <SafeAreaView className="flex-1 bg-background p-4 flex items-center justify-center">
                <Text className="text-destructive mb-4">Error loading quests</Text>
                <Button onPress={refetch}><Text>Retry</Text></Button>
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-background">
            <View className="px-4 py-4 flex-row justify-between items-center">
                <View>
                    <Text className="text-3xl font-bold mb-2">Quests</Text>
                    <Text className="text-muted-foreground mb-6">Complete quests to earn XP and rewards.</Text>
                </View>
                <TouchableOpacity onPress={() => router.push('/admin/quests')} className="p-2 bg-muted rounded-full">
                    <Shield size={24} className="text-foreground" />
                </TouchableOpacity>
            </View>

            <ScrollView
                contentContainerStyle={{ paddingBottom: 100 }}
                refreshControl={<RefreshControl refreshing={loading} onRefresh={refetch} />}
                className="px-4"
            >
                {quests.map((quest) => (
                    <QuestCard
                        key={quest.id}
                        quest={quest}
                        onPress={() => handlePress(quest.id)}
                    />
                ))}

                {quests.length === 0 && !loading && (
                    <View className="items-center py-10">
                        <Text className="text-muted-foreground">No quests available right now.</Text>
                    </View>
                )}
            </ScrollView>
        </SafeAreaView>
    );
}
