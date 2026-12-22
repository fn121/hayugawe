"use client";

import { useState } from "react";
import { ChevronDown, ChevronRight } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import type { Task } from "@/client/task"; // sesuaikan dengan path tipe Task Anda

export function CollapsibleTaskSection({
  title,
  tasks,
  emptyMessage,
  defaultOpen = true,
  children,
}: {
  title: string;
  tasks: Task[];
  emptyMessage: string;
  defaultOpen?: boolean;
  children: React.ReactNode;
}) {
  const [isOpen, setIsOpen] = useState(defaultOpen);

  return (
    <section className="space-y-2.5">
      <button
        type="button"
        onClick={() => setIsOpen((prev) => !prev)}
        className="flex w-full items-center justify-between rounded-md py-1 text-left transition-colors hover:text-foreground text-muted-foreground"
      >
        <div className="flex items-center gap-1.5">
          {isOpen ? (
            <ChevronDown className="h-4 w-4" />
          ) : (
            <ChevronRight className="h-4 w-4" />
          )}
          <h3 className="text-sm font-semibold">{title}</h3>
        </div>
        <Badge variant="secondary">{tasks.length}</Badge>
      </button>

      {isOpen && (
        <>
          {tasks.length === 0 ? (
            <div className="rounded-md border border-dashed py-6 text-center text-xs text-muted-foreground">
              {emptyMessage}
            </div>
          ) : (
            <ul className="divide-y divide-border rounded-md border">
              {children}
            </ul>
          )}
        </>
      )}
    </section>
  );
}
