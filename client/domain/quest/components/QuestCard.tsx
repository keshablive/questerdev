import React, { memo } from 'react';
import { View, TouchableOpacity } from 'react-native';
import { Text } from '@/core/ui/Text';
import { Card, CardHeader, CardTitle, CardDescription, CardContent, CardFooter } from '@/core/ui/Card';
import { Badge } from '@/core/ui/Badge';
import { QuestCardProps } from '@/domain/quest/types/quest';
import { getDifficultyColor, getDifficultyLabel } from '@/core/lib/utils';

/**
 * Quest card component for quest list
 * Shows type badge, difficulty, title, description, XP rewards, and enrollment status
 */
export const QuestCard = memo(function QuestCard({ quest, onPress }: QuestCardProps) {
    const difficultyStyle = getDifficultyColor(quest.difficulty);

    const getTypeBadge = () => {
        switch (quest.type) {
            case 'boss':
                return <Badge className="bg-red-600"><Text className="text-white text-xs">BOSS</Text></Badge>;
            case 'daily':
                return <Badge className="bg-blue-600"><Text className="text-white text-xs">DAILY</Text></Badge>;
            default:
                return <Badge variant="secondary"><Text className="text-xs">Quest</Text></Badge>;
        }
    };

    return (
        <TouchableOpacity onPress={onPress} activeOpacity={0.8}>
            <Card className="mb-4">
                <CardHeader className="flex-row justify-between items-start">
                    <View className="flex-1 mr-2">
                        <View className="flex-row items-center gap-2 mb-1">
                            {getTypeBadge()}
                            <Badge variant="outline" className={difficultyStyle}>
                                <Text className="text-xs">Lvl {quest.difficulty}</Text>
                            </Badge>
                        </View>
                        <CardTitle className="text-xl">{quest.title}</CardTitle>
                    </View>
                    <View className="items-end">
                        <Text className="font-bold text-primary">+{quest.xp_reward} XP</Text>
                        {quest.coin_reward > 0 && (
                            <Text className="text-xs text-yellow-600">+{quest.coin_reward} Coins</Text>
                        )}
                    </View>
                </CardHeader>
                <CardContent>
                    <CardDescription numberOfLines={2}>{quest.description}</CardDescription>
                </CardContent>
                <CardFooter className="flex-row justify-between items-center">
                    <Text className="text-xs text-muted-foreground">{quest.steps?.length || 0} Steps</Text>
                    {quest.my_enrollment ? (
                        <Badge className="bg-green-500"><Text className="text-white text-xs">Enrolled</Text></Badge>
                    ) : (
                        <Text className="text-xs text-primary font-medium">Tap to View</Text>
                    )}
                </CardFooter>
            </Card>
        </TouchableOpacity>
    );
});
