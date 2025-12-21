export type QuestType = 'standard' | 'boss' | 'daily';
export type StepType = 'action' | 'quiz' | 'video' | 'document';
export type ProgressStatus = 'pending' | 'approved' | 'rejected' | 'completed';
export type EnrollmentStatus = 'in_progress' | 'completed' | 'abandoned';
export type QuestDifficulty = 1 | 2 | 3; // 1: Easy, 2: Medium, 3: Hard

export interface Quest {
    id: string;
    tenant_id: string;
    title: string;
    description: string;
    image_url?: string;
    type: QuestType;
    difficulty: QuestDifficulty;
    xp_reward: number;
    coin_reward: number;
    is_active: boolean;
    is_published: boolean;
    is_sequential: boolean;
    max_enrollees?: number;
    time_limit?: number; // minutes
    created_by: string;
    created_at: string;
    updated_at: string;

    // Relationships
    steps?: Step[];
    enrollment_count?: number; // From aggregations
    my_enrollment?: Enrollment; // If user is enrolled
}

export interface Step {
    id: string;
    quest_id: string;
    title: string;
    description?: string;
    order: number;
    step_type: StepType;
    xp_reward: number;
    coin_reward: number;
    is_optional: boolean;
    is_locked?: boolean; // Computed for frontend
    content_data: string | object; // JSON string or parsed object

    // Relationships
    my_progress?: Progress;
}

export interface Enrollment {
    id: string;
    user_id: string;
    quest_id: string;
    status: EnrollmentStatus;
    current_step: number;
    completed_steps: number;
    total_steps: number;
    enrolled_at: string;
    completed_at?: string;
    last_activity_at: string;
    lives_remaining?: number; // For Boss Quests
}

export interface Progress {
    id: string;
    user_id: string;
    quest_id: string;
    step_id: string;
    is_completed: boolean;
    completed_at?: string;
    metadata?: string | object;

    // New fields for verification
    status: ProgressStatus;
    proof_url?: string;
    failed_attempts: number;
    last_attempt_at?: string;
}

// Admin Types
export interface PendingProofResponse {
    id: string; // Progress ID
    quest_id: string;
    quest_title: string;
    step_id: string;
    step_title: string;
    user_id: string;
    user_email: string;
    proof_url: string; // The URL to the proof image/doc
    status: string;
    submitted_at: string;
}

export interface VerifyProofInput {
    status: 'approved' | 'rejected';
    reason?: string;
}

export interface QuizOption {
    id: string;
    text: string;
}

export interface QuizQuestion {
    id: string;
    text: string;
    options: QuizOption[];
    correct_answer?: string;
}

export interface QuizContentData {
    passing_score: number;
    questions: QuizQuestion[];
}

// ==========================================
// COMPONENT PROPS (Task 8)
// ==========================================

/** Props for QuestCard component */
export interface QuestCardProps {
    quest: Quest;
    onPress?: () => void;
}

