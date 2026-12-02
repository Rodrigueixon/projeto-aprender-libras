import { apiRequest } from "@/services/api/client";
import type {
  AccessibilityPreferences,
  AttemptHistoryItem,
  AttemptInput,
  AttemptResult,
  CompleteLessonResult,
  Course,
  DictionaryEntry,
  DueReviewItem,
  LessonDetail,
  MeResponse,
  PaginatedResponse,
  ProgressSummary,
  PublicationHistoryItem,
  PublicExercise,
  ReviewSubmitResult,
  StudioCourseItem,
  UnitWithLessons,
  UserProfile,
} from "@/types/api.types";

export interface AuthTokenResponse {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: {
    id: string;
    email: string;
    display_name: string;
    role: "student" | "instructor" | "admin";
  };
}

export const authApi = {
  register: (body: {
    email: string;
    password: string;
    display_name: string;
    accept_terms: boolean;
  }) =>
    apiRequest<AuthTokenResponse>("/api/v1/auth/register", {
      method: "POST",
      body,
      auth: false,
    }),
  login: (body: { email: string; password: string }) =>
    apiRequest<AuthTokenResponse>("/api/v1/auth/login", {
      method: "POST",
      body,
      auth: false,
    }),
  logout: () =>
    apiRequest<void>("/api/v1/auth/logout", {
      method: "POST",
      auth: false,
    }),
};

export const usersApi = {
  getMe: () => apiRequest<MeResponse>("/api/v1/me"),
  updateProfile: (body: {
    display_name?: string;
    daily_goal_lessons?: number;
    timezone?: string;
  }) => apiRequest<UserProfile>("/api/v1/me/profile", { method: "PATCH", body }),
  updatePreferences: (body: Partial<Omit<AccessibilityPreferences, "updated_at">>) =>
    apiRequest<AccessibilityPreferences>("/api/v1/me/preferences", {
      method: "PATCH",
      body,
    }),
};

export const coursesApi = {
  list: (params?: {
    language_code?: string;
    level?: string;
    page?: number;
    page_size?: number;
  }) =>
    apiRequest<PaginatedResponse<Course>>("/api/v1/courses", {
      query: params,
    }),
  getBySlugOrId: (slugOrId: string) =>
    apiRequest<Course>(`/api/v1/courses/${encodeURIComponent(slugOrId)}`),
  listUnits: (courseId: string) =>
    apiRequest<{ items: UnitWithLessons[] }>(
      `/api/v1/courses/${encodeURIComponent(courseId)}/units`
    ),
  enroll: (courseId: string) =>
    apiRequest<{ course_id: string; enrolled: boolean }>(
      `/api/v1/courses/${encodeURIComponent(courseId)}/enroll`,
      { method: "POST" }
    ),
};

export const lessonsApi = {
  get: (lessonId: string) =>
    apiRequest<LessonDetail>(`/api/v1/lessons/${encodeURIComponent(lessonId)}`),
  listExercises: (lessonId: string) =>
    apiRequest<{ items: PublicExercise[] }>(
      `/api/v1/lessons/${encodeURIComponent(lessonId)}/exercises`
    ),
  submitAttempt: (lessonId: string, exerciseId: string, body: AttemptInput) =>
    apiRequest<AttemptResult>(
      `/api/v1/lessons/${encodeURIComponent(lessonId)}/exercises/${encodeURIComponent(exerciseId)}/attempts`,
      { method: "POST", body }
    ),
  complete: (lessonId: string) =>
    apiRequest<CompleteLessonResult>(
      `/api/v1/lessons/${encodeURIComponent(lessonId)}/complete`,
      { method: "POST" }
    ),
};

export const dictionaryApi = {
  search: (params?: {
    q?: string;
    course_id?: string;
    category?: string;
    hand_configuration?: string;
    point_of_articulation?: string;
    page?: number;
    page_size?: number;
  }) =>
    apiRequest<PaginatedResponse<DictionaryEntry>>("/api/v1/dictionary", {
      query: params,
    }),
  getDetail: (entryId: string) =>
    apiRequest<DictionaryEntry>(
      `/api/v1/dictionary/${encodeURIComponent(entryId)}`
    ),
};

export const progressApi = {
  getSummary: () => apiRequest<ProgressSummary>("/api/v1/progress"),
  getHistory: (params?: { page?: number; page_size?: number }) =>
    apiRequest<PaginatedResponse<AttemptHistoryItem>>("/api/v1/progress/history", {
      query: params,
    }),
};

export const reviewsApi = {
  listDue: (params?: { page?: number; page_size?: number }) =>
    apiRequest<PaginatedResponse<DueReviewItem>>("/api/v1/reviews/due", {
      query: params,
    }),
  submit: (entryId: string, body: { is_correct: boolean; response_time_ms?: number }) =>
    apiRequest<ReviewSubmitResult>(
      `/api/v1/reviews/${encodeURIComponent(entryId)}/submit`,
      { method: "POST", body }
    ),
};

export const contentApi = {
  listCourses: (params?: { page?: number; page_size?: number }) =>
    apiRequest<PaginatedResponse<StudioCourseItem>>("/api/v1/content/courses", {
      query: params,
    }),
  createCourse: (body: {
    slug: string;
    title: string;
    description: string;
    language_code: string;
    level: string;
    objectives?: string;
  }) =>
    apiRequest<{ id: string; content_status: string }>("/api/v1/content/courses", {
      method: "POST",
      body,
    }),
  createUnit: (
    courseId: string,
    body: {
      title: string;
      description: string;
      learning_objectives?: string;
      display_order: number;
    }
  ) =>
    apiRequest<{ id: string; content_status: string }>(
      `/api/v1/content/courses/${encodeURIComponent(courseId)}/units`,
      { method: "POST", body }
    ),
  createLesson: (
    unitId: string,
    body: {
      title: string;
      description: string;
      introduction?: string;
      lesson_type?: "standard" | "review" | "checkpoint";
      display_order: number;
    }
  ) =>
    apiRequest<{ id: string; content_status: string }>(
      `/api/v1/content/units/${encodeURIComponent(unitId)}/lessons`,
      { method: "POST", body }
    ),
  createDictionaryEntry: (body: {
    course_id: string;
    canonical_key: string;
    term_pt: string;
    category: string;
    usage_context?: string;
    regional_variations?: string;
    source_reference?: string;
    libras?: {
      gloss: string;
      hand_configuration?: string;
      point_of_articulation?: string;
      movement_type?: string;
      palm_orientation?: string;
      non_manual_expressions?: string;
    };
  }) =>
    apiRequest<{ id: string; content_status: string }>("/api/v1/content/dictionary", {
      method: "POST",
      body,
    }),
  registerMedia: (body: {
    course_id?: string;
    dictionary_entry_id?: string;
    media_type: "video" | "image";
    angle?: "front" | "side" | "three_quarters" | "none";
    storage_key: string;
    public_url: string;
    mime_type: string;
    size_bytes: number;
    signaler_credit: string;
    license_type: string;
    consent_reference?: string;
  }) =>
    apiRequest<{ id: string }>("/api/v1/content/media", {
      method: "POST",
      body,
    }),
  submitReview: (entityType: string, entityId: string, notes?: string) =>
    apiRequest<{ content_status: string }>(
      `/api/v1/content/${encodeURIComponent(entityType)}/${encodeURIComponent(entityId)}/submit-review`,
      { method: "POST", body: { notes: notes || "" } }
    ),
  validate: (
    entityType: string,
    entityId: string,
    body: { approved: boolean; validated_by?: string; notes?: string }
  ) =>
    apiRequest<{ content_status: string }>(
      `/api/v1/content/${encodeURIComponent(entityType)}/${encodeURIComponent(entityId)}/validate`,
      { method: "POST", body }
    ),
  publish: (entityType: string, entityId: string, notes?: string) =>
    apiRequest<{ content_status: string }>(
      `/api/v1/content/${encodeURIComponent(entityType)}/${encodeURIComponent(entityId)}/publish`,
      { method: "POST", body: { notes: notes || "" } }
    ),
  archive: (entityType: string, entityId: string, notes?: string) =>
    apiRequest<{ content_status: string }>(
      `/api/v1/content/${encodeURIComponent(entityType)}/${encodeURIComponent(entityId)}/archive`,
      { method: "POST", body: { notes: notes || "" } }
    ),
  listHistory: (params?: { page?: number; page_size?: number }) =>
    apiRequest<PaginatedResponse<PublicationHistoryItem>>("/api/v1/content/history", {
      query: params,
    }),
};
