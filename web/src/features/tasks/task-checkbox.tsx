"use client";

import { useOptimistic, useTransition } from "react";
import { Checkbox } from "@/components/ui/checkbox";
import { toggleTaskAction } from "./actions";

interface TaskCheckboxProps {
  taskId: string;
  isDone: boolean;
}

export function TaskCheckbox({ taskId, isDone }: TaskCheckboxProps) {
  const [isPending, startTransition] = useTransition();
  const [optimisticDone, setOptimisticDone] = useOptimistic(isDone);

  function handleCheckedChange(checked: boolean | "indeterminate") {
    if (typeof checked !== "boolean") return;

    startTransition(async () => {
      setOptimisticDone(checked);
      await toggleTaskAction(taskId, checked);
    });
  }

  return (
    <Checkbox
      id={`task-${taskId}`}
      checked={optimisticDone}
      onCheckedChange={handleCheckedChange}
      disabled={isPending}
    />
  );
}
