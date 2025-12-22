import React, { useEffect, useState } from 'react';
import { View, ScrollView, Alert, ActivityIndicator, TouchableOpacity } from 'react-native';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Text } from '@/core/ui/Text';
import { Badge } from '@/core/ui/Badge';
import { Button } from '@/core/ui/Button';
import { Card } from '@/core/ui/Card';
import { useQuest, useQuestActions } from '@/domain/quest/hooks/useQuest';
import { Quest, Step } from '@/domain/quest/types/quest';
import { ChevronRight, Trophy, Coins, Clock, ShieldAlert } from 'lucide-react-native';
import { QuizModal } from '@/domain/quest/components/QuizModal';
import { ProofUploader } from '@/domain/quest/components/ProofUploader';

export default function QuestDetailScreen() {
    const { id } = useLocalSearchParams<{ id: string }>();
    const router = useRouter();
    const { quest, loading: loadingQuest, error: errorQuest, refetch } = useQuest(id);
    const { enroll, abandon, completeStep, submitQuiz, loading: loadingAction } = useQuestActions();

    const [processing, setProcessing] = useState(false);
    const [activeStep, setActiveStep] = useState<Step | null>(null);
    const [modalType, setModalType] = useState<'none' | 'quiz' | 'proof'>('none');

    if (loadingQuest || !quest) {
        return (
            <SafeAreaView className="flex-1 bg-background items-center justify-center">
                <ActivityIndicator size="large" />
            </SafeAreaView>
        );
    }

    if (errorQuest) {
        return (
            <SafeAreaView className="flex-1 bg-background items-center justify-center">
                <Text className="text-destructive">Failed to load quest</Text>
                <Button onPress={refetch} variant="outline" className="mt-4"><Text>Retry</Text></Button>
            </SafeAreaView>
        );
    }

    const handleEnroll = async () => {
        setProcessing(true);
        try {
            await enroll(quest.id);
            refetch(); // Reload to get updated enrollment status
        } catch (e: unknown) {
            const message = e instanceof Error ? e.message : 'An error occurred';
            Alert.alert("Enrollment Failed", message);
        } finally {
            setProcessing(false);
        }
    };

    const handleAbandon = async () => {
        Alert.alert(
            "Abandon Quest",
            "Are you sure? You will lose all progress.",
            [
                { text: "Cancel", style: "cancel" },
                {
                    text: "Abandon",
                    style: "destructive",
                    onPress: async () => {
                        setProcessing(true);
                        try {
                            await abandon(quest.id);
                            refetch();
                        } catch (e: unknown) {
                            const message = e instanceof Error ? e.message : 'An error occurred';
                            Alert.alert("Error", message);
                        } finally {
                            setProcessing(false);
                        }
                    }
                }
            ]
        );
    };

    const handleStepPress = (step: Step) => {
        if (!quest.my_enrollment) {
            Alert.alert("Not Enrolled", "Please enroll in this quest to start.");
            return;
        }

        // Check if locked
        if (quest.is_sequential) {
            const currentStepOrder = quest.my_enrollment.current_step;
            if (step.order > currentStepOrder) {
                Alert.alert("Locked", "Complete previous steps to unlock.");
                return;
            }
        }

        // Check if already completed
        if (step.my_progress?.is_completed) {
            Alert.alert("Completed", "You have already completed this step.");
            return;
        }

        setActiveStep(step);

        if (step.step_type === 'quiz') {
            setModalType('quiz');
        } else if (step.step_type === 'action') {
            setModalType('proof');
        } else {
            // For video/document, maybe auto-complete after viewing?
            Alert.alert(
                "Step Content",
                step.description || "View content",
                [
                    { text: "Cancel", style: "cancel" },
                    { text: "Mark Complete", onPress: () => onCompleteStep(step.id) }
                ]
            );
        }
    };

    const onCompleteStep = async (stepId: string) => {
        setProcessing(true);
        try {
            await completeStep(quest.id, stepId);
            refetch();
            Alert.alert("Success", "Step completed!");
        } catch (e: unknown) {
            const message = e instanceof Error ? e.message : 'An error occurred';
            Alert.alert("Error", message);
        } finally {
            setProcessing(false);
        }
    };

    const handleQuizSubmit = async (answers: { question_id: string; selected_option: string }[]) => {
        if (!activeStep) return;
        setProcessing(true);
        try {
            await submitQuiz(quest.id, activeStep.id, answers);
            setModalType('none');
            setActiveStep(null);
            refetch();
            Alert.alert("Success", "Quiz passed!");
        } catch (e: unknown) {
            const message = e instanceof Error ? e.message : 'Failed';
            Alert.alert("Failed", message);
        } finally {
            setProcessing(false);
        }
    };

    const handleProofSubmit = async (uri: string) => {
        if (!activeStep) return;
        setProcessing(true);
        try {
            await completeStep(quest.id, activeStep.id, uri);
            setModalType('none');
            setActiveStep(null);
            refetch();
            Alert.alert("Success", "Proof submitted for verification!");
        } catch (e: unknown) {
            const message = e instanceof Error ? e.message : 'Failed';
            Alert.alert("Failed", message);
        } finally {
            setProcessing(false);
        }
    };

    const isEnrolled = !!quest.my_enrollment;

    // Helper to parse questionnaire content data
    const getQuizQuestions = () => {
        if (!activeStep || activeStep.step_type !== 'quiz') return [];
        try {
            const data = typeof activeStep.content_data === 'string'
                ? JSON.parse(activeStep.content_data)
                : activeStep.content_data;
            return data.questions || [];
        } catch (e) {
            console.error("Failed to parse quiz data", e);
            return [];
        }
    };

    return (
        <SafeAreaView className="flex-1 bg-background">
            <ScrollView contentContainerStyle={{ paddingBottom: 100 }}>
                {/* Header Image Placeholder */}
                <View className="h-48 bg-muted w-full items-center justify-center mb-4">
                    <Trophy size={48} className="text-muted-foreground" />
                </View>

                <View className="px-4">
                    <View className="flex-row justify-between items-start mb-2">
                        <Text className="text-3xl font-bold flex-1 mr-2">{quest.title}</Text>
                        <Badge variant="outline"><Text>Lvl {quest.difficulty}</Text></Badge>
                    </View>

                    {quest.type === 'boss' && (
                        <View className="flex-row items-center mb-2 bg-red-100 p-2 rounded-md">
                            <ShieldAlert size={16} className="text-red-600 mr-2" />
                            <Text className="text-red-800 text-xs font-bold">Boss Quest: {quest.my_enrollment?.lives_remaining ?? 3} Lives Left</Text>
                        </View>
                    )}

                    <Text className="text-muted-foreground mb-4">{quest.description}</Text>

                    <View className="flex-row justify-around bg-card p-4 rounded-lg mb-6 shadow-sm border border-border">
                        <View className="items-center">
                            <Trophy size={20} className="text-primary mb-1" />
                            <Text className="font-bold">{quest.xp_reward} XP</Text>
                        </View>
                        <View className="items-center">
                            <Coins size={20} className="text-yellow-500 mb-1" />
                            <Text className="font-bold">{quest.coin_reward} Coins</Text>
                        </View>
                        <View className="items-center">
                            <Clock size={20} className="text-blue-500 mb-1" />
                            <Text className="font-bold">{quest.time_limit ? `${quest.time_limit}m` : 'No Limit'}</Text>
                        </View>
                    </View>

                    <Text className="text-xl font-bold mb-4">Steps</Text>
                    <View className="gap-3">
                        {quest.steps?.sort((a, b) => a.order - b.order).map((step) => {
                            const isLocked = isEnrolled && quest.is_sequential && step.order > (quest.my_enrollment?.current_step || 1);
                            const completed = step.my_progress?.is_completed;
                            const pending = step.my_progress?.status === 'pending';

                            return (
                                <Card key={step.id} className={`mb-2 ${isLocked ? 'opacity-50' : ''} border-l-4 ${completed ? 'border-l-green-500' : pending ? 'border-l-yellow-500' : 'border-l-transparent'}`}>
                                    <View className="p-4 flex-row items-center">
                                        <View className={`w-8 h-8 rounded-full items-center justify-center mr-3 ${completed ? 'bg-green-100' : pending ? 'bg-yellow-100' : 'bg-muted'}`}>
                                            <Text className={`${completed ? 'text-green-800' : pending ? 'text-yellow-800' : 'text-muted-foreground'} font-bold`}>{step.order}</Text>
                                        </View>
                                        <View className="flex-1">
                                            <Text className="font-semibold text-base">{step.title}</Text>
                                            <Text className="text-xs text-muted-foreground capitalize">{step.step_type} • {step.xp_reward} XP</Text>
                                        </View>
                                        {!isLocked && !completed && !pending && (
                                            <TouchableOpacity onPress={() => handleStepPress(step)}>
                                                <ChevronRight size={20} className="text-muted-foreground" />
                                            </TouchableOpacity>
                                        )}
                                        {pending && <Text className="text-xs text-yellow-600 font-medium">Pending</Text>}
                                        {completed && <Text className="text-xs text-green-600 font-medium">Done</Text>}
                                    </View>
                                </Card>
                            );
                        })}
                    </View>
                </View>
            </ScrollView>

            <View className="p-4 border-t border-border bg-background">
                {!isEnrolled ? (
                    <Button onPress={handleEnroll} disabled={processing || loadingAction}>
                        {processing ? <ActivityIndicator color="white" /> : <Text>Enroll Now</Text>}
                    </Button>
                ) : (
                    <Button onPress={handleAbandon} variant="destructive" disabled={processing || loadingAction}>
                        {processing ? <ActivityIndicator color="white" /> : <Text>Abandon Quest</Text>}
                    </Button>
                )}
            </View>

            <QuizModal
                visible={modalType === 'quiz'}
                onClose={() => setModalType('none')}
                onSubmit={handleQuizSubmit}
                questions={getQuizQuestions()}
                loading={processing}
            />

            <ProofUploader
                visible={modalType === 'proof'}
                onClose={() => setModalType('none')}
                onSubmit={handleProofSubmit}
                loading={processing}
            />
        </SafeAreaView>
    );
}
