"use client";

import { Task } from "@/client/task";
import { toggleTaskAction } from "./actions";

export function CheckButton({ task }: { task: Task }) {
  return (
    <input
      type="checkbox"
      checked={task.is_done}
      onChange={async () => {
        toggleTaskAction(task.id, task.is_done);
      }}
    />
  );
}
