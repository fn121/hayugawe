import { Suspense } from "react";
import { getTaskList, Task } from "@/client/task";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { TaskCheckbox } from "./task-checkbox";
import { createTaskAction } from "./actions";
import { handleApiResponse } from "@/common/api";
import { DeleteTaskButton } from "./delete-task-button";
import { Badge } from "@/components/ui/badge"; // opsional, jika sudah install badge shadcn
import { CollapsibleTaskSection } from "./collapsible-task-section";

async function TaskList() {
  const { data: tasks, error } = await handleApiResponse(getTaskList());

  if (error) {
    return (
      <div className="rounded-md border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
        Gagal memuat daftar tugas. Silakan coba beberapa saat lagi.
      </div>
    );
  }

  if (!tasks || tasks.length === 0) {
    return (
      <div className="py-8 text-center text-sm text-muted-foreground">
        Belum ada tugas. Tambahkan tugas baru di atas!
      </div>
    );
  }

  // Pisahkan data berdasarkan status is_done
  const todoTasks = tasks.filter((task) => !task.is_done);
  const doneTasks = tasks.filter((task) => task.is_done);

  return (
    <div className="space-y-6">
      <CollapsibleTaskSection
        title="Belum Selesai"
        tasks={todoTasks}
        emptyMessage="Semua tugas sudah selesai!"
        defaultOpen={true}
      >
        {todoTasks.map((task) => (
          <TaskItem key={task.id} task={task} />
        ))}
      </CollapsibleTaskSection>

      <CollapsibleTaskSection
        title="Selesai"
        tasks={doneTasks}
        emptyMessage="Belum ada tugas yang diselesaikan."
        defaultOpen={false} // Default tertutup agar fokus ke Todo
      >
        {doneTasks.map((task) => (
          <TaskItem key={task.id} task={task} />
        ))}
      </CollapsibleTaskSection>
    </div>
  );
}

function TaskItem({ task }: { task: Task }) {
  return (
    <li className="flex items-center gap-3 p-3.5 transition-colors hover:bg-muted/50">
      <TaskCheckbox taskId={task.id} isDone={task.is_done} />
      <label
        htmlFor={`task-${task.id}`}
        className={`flex-1 cursor-pointer select-none text-sm ${
          task.is_done ? "text-muted-foreground line-through" : "font-medium"
        }`}
      >
        {task.title}
      </label>
      <DeleteTaskButton taskId={task.id} />
    </li>
  );
}

function FormAddTask() {
  return (
    <form
      data-testid="add-task-form"
      action={createTaskAction}
      className="flex w-full items-center gap-2"
    >
      <Input
        type="text"
        name="title"
        placeholder="Tulis tugas baru..."
        required
        className="flex-1"
      />
      <Button type="submit">Tambah</Button>
    </form>
  );
}

function TaskListSkeleton() {
  return (
    <div className="space-y-2 rounded-md border p-3">
      <Skeleton className="h-9 w-full" />
      <Skeleton className="h-9 w-full" />
      <Skeleton className="h-9 w-full" />
    </div>
  );
}

export function TasksPage() {
  return (
    <main className="container mx-auto max-w-2xl px-4 py-10">
      <Card>
        <CardHeader>
          <CardTitle className="text-2xl">Daftar Tugas</CardTitle>
          <CardDescription>
            Kelola dan pantau progres pekerjaan harianmu.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          <FormAddTask />
          <Suspense fallback={<TaskListSkeleton />}>
            <TaskList />
          </Suspense>
        </CardContent>
      </Card>
    </main>
  );
}
