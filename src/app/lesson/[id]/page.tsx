import React from "react";
import { LessonPlayerClient } from "@/features/lesson-player/components/LessonPlayerClient";

export default async function LessonPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <LessonPlayerClient lessonId={id} />;
}
