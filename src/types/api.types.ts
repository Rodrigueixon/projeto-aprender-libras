/**
 * Contratos tipados da REST API v1 do backend Go (alinhados a backend/api/openapi.yaml).
 */

export interface FieldError {
  field: string;
  message: string;
}

export interface ProblemDetails {
  type: string;
  title: string;
  status: number;
  detail?: string;
  request_id?: string;
  errors?: FieldError[];
}

export interface PaginationMeta {
  page: number;
  page_size: number;
  total: number;
  total_pages: number;
}

export interface PaginatedResponse<T> {
  items: T[];
  pagination: PaginationMeta;
}

export type UserRole = "student" | "instructor" | "admin";

export interface UserProfile {
  display_name: string;
  daily_goal_lessons: number;
  timezone: string;
  updated_at: string;
}

export interface AccessibilityPreferences {
  high_contrast: boolean;
  reduced_motion: boolean;
  show_gloss_captions: boolean;
  default_video_speed: 0.5 | 0.75 | 1;
  haptic_feedback: boolean;
  updated_at: string;
}

export interface MeResponse {
  id: string;
  email: string;
  role: UserRole;
  is_active: boolean;
  created_at: string;
  profile: UserProfile;
  preferences: AccessibilityPreferences;
}

export interface Course {
  id: string;
  slug: string;
  title: string;
  description: string;
  language_code: string;
  level: string;
  modality: string;
  prerequisites: string;
  objectives: string;
  competencies: string;
  display_order: number;
  content_status: string;
  is_enrolled: boolean;
  progress_percent: number;
}

export type LessonStatus = "locked" | "available" | "in_progress" | "completed";
export type LessonType = "standard" | "review" | "checkpoint";

export interface LessonSummary {
  id: string;
  title: string;
  description: string;
  lesson_type: LessonType;
  display_order: number;
  estimated_minutes: number;
  min_mastery_percent: number;
  status: LessonStatus;
  best_score_percent: number;
}

export interface UnitWithLessons {
  id: string;
  course_id: string;
  title: string;
  description: string;
  learning_objectives: string;
  application_contexts: string;
  display_order: number;
  min_mastery_percent: number;
  lessons: LessonSummary[];
}

export interface LessonDetail {
  id: string;
  unit_id: string;
  course_id: string;
  title: string;
  description: string;
  introduction: string;
  explanation: string;
  lesson_type: LessonType;
  display_order: number;
  estimated_minutes: number;
  min_mastery_percent: number;
  status: LessonStatus;
  best_score_percent: number;
  exercise_count: number;
}

export type ExerciseType =
  | "sign_recognition"
  | "sign_meaning_match"
  | "parameter_identification"
  | "communicative_situation"
  | "non_manual_expression"
  | "sign_in_context"
  | "structure_ordering";

export interface PublicOption {
  id: string;
  option_text?: string;
  media_url?: string;
  media_type?: string;
  display_order: number;
}

export interface PublicExercise {
  id: string;
  lesson_id: string;
  dictionary_entry_id?: string;
  exercise_type: ExerciseType;
  prompt: string;
  show_gloss_hint: boolean;
  sign_gloss?: string;
  media_url?: string;
  media_type?: string;
  display_order: number;
  already_answered_correctly: boolean;
  config: Record<string, unknown>;
  options: PublicOption[];
}

export interface AttemptInput {
  selected_option_id?: string;
  ordered_tokens?: string[];
  response_time_ms?: number;
}

export interface AttemptResult {
  attempt_id: string;
  exercise_id: string;
  is_correct: boolean;
  correct_option_id?: string;
  accepted_order?: string[];
  feedback_explanation: string;
  sign_gloss?: string;
}

export interface CompleteLessonResult {
  lesson_id: string;
  passed: boolean;
  score_percent: number;
  min_mastery_percent: number;
  next_lesson_id?: string;
  scheduled_reviews: number;
}

export interface LibrasMetadata {
  gloss: string;
  hand_configuration: string;
  point_of_articulation: string;
  movement_type: string;
  palm_orientation: string;
  non_manual_expressions: string;
  requires_full_torso_frame: boolean;
}

export interface MediaItem {
  id: string;
  media_type: "video" | "image";
  angle: string;
  public_url: string;
  mime_type: string;
  duration_ms?: number;
  signaler_credit: string;
  license_type: string;
  is_loopable: boolean;
}

export interface DictionaryEntry {
  id: string;
  course_id: string;
  canonical_key: string;
  term_pt: string;
  category: string;
  usage_context: string;
  regional_variations: string;
  source_reference: string;
  content_status: string;
  validated_by?: string;
  validated_at?: string;
  libras?: LibrasMetadata;
  media?: MediaItem[];
}

export interface CompetencySummary {
  course_id: string;
  unit_id: string;
  unit_title: string;
  mastery_percent: number;
  mastered_items_count: number;
  total_items_count: number;
  status: "not_started" | "in_progress" | "mastered";
}

export interface StudyDay {
  date: string;
  lessons_completed: number;
  reviews_completed: number;
}

export interface ProgressSummary {
  completed_lessons: number;
  mastered_items: number;
  learning_items: number;
  due_reviews_count: number;
  recent_accuracy_percent: number;
  competencies: CompetencySummary[];
  recent_study_days: StudyDay[];
}

export interface AttemptHistoryItem {
  id: string;
  lesson_id: string;
  exercise_id: string;
  is_correct: boolean;
  created_at: string;
}

export interface DueReviewItem {
  dictionary_entry_id: string;
  course_id: string;
  term_pt: string;
  category: string;
  gloss?: string;
  ease_factor: number;
  mastery_level: "new" | "learning" | "reviewing" | "mastered";
  interval_days: number;
  repetitions: number;
  next_review_at: string;
  last_reviewed_at?: string;
}

export interface ReviewSubmitResult {
  dictionary_entry_id: string;
  ease_factor: number;
  interval_days: number;
  repetitions: number;
  mastery_level: "new" | "learning" | "reviewing" | "mastered";
  next_review_at: string;
}

export interface StudioCourseItem {
  id: string;
  slug: string;
  title: string;
  description: string;
  language_code: string;
  level: string;
  content_status: "rascunho" | "em_revisao" | "validado" | "publicado" | "arquivado";
  updated_at: string;
}

export interface PublicationHistoryItem {
  id: string;
  entity_type: "course" | "unit" | "lesson" | "dictionary_entry";
  entity_id: string;
  from_status: string;
  to_status: string;
  actor_user_id?: string;
  notes: string;
  created_at: string;
}
