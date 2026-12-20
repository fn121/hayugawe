"use client";

import { toggleTaskAction } from "./actions";
import { Task } from "./page";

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
