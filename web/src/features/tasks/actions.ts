"use server";

import { revalidatePath } from "next/cache";
import { createTask, markTaskAsDone, markTaskAsTodo } from "@/client/task";

// export async function markTaskAsDone(taskID: string) {
//   // @TODO: handle not ok status response
//   await fetch(`${baseApiUrl}/api/tasks/${taskID}/status/done`, {
//     method: "PATCH",
//   });

//   refresh();
// }

// export async function markTaskAsTodo(taskID: string) {
//   // @TODO: handle not ok status response
//   await fetch(`${baseApiUrl}/api/tasks/${taskID}/status/todo`, {
//     method: "PATCH",
//   });

//   refresh();
// }

export async function createTaskAction(formData: FormData) {
  const title = formData.get("title")?.toString().trim();
  if (!title) return;

  const { error } = await createTask({
    body: { title },
  });

  if (error) {
    console.error("Gagal membuat tugas:", error);
    return;
  }

  revalidatePath("/tasks"); // Sesuaikan dengan route halaman tasks-mu
}

export async function toggleTaskAction(taskId: string, isDone: boolean) {
  if (isDone) {
    const { error } = await markTaskAsDone({
      path: { taskId },
    });

    if (error) {
      console.error("Gagal mengubah status tugas:", error);
      return;
    }
  } else {
    const { error } = await markTaskAsTodo({
      path: { taskId },
    });
    if (error) {
      console.error("Gagal mengubah status tugas:", error);
      return;
    }
  }

  revalidatePath("/tasks");
}
