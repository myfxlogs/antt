import { describe, expect, it, vi } from "vitest";
import { render } from "@testing-library/react";
import React from "react";
import { buildStrategyTemplateColumns } from "./StrategyTemplateColumns";

const mockT = (key: string) => key;

describe("buildStrategyTemplateColumns", () => {
  it("actions column does not throw when template id is missing", () => {
    const cols = buildStrategyTemplateColumns({
      t: mockT as any,
      onBacktest: vi.fn(),
      onViewCode: vi.fn(),
      onCopyToCreate: vi.fn(),
      onEdit: vi.fn(),
      onDelete: vi.fn(),
      onLaunchSchedule: vi.fn(),
      onOpenTemplateHub: vi.fn(),
    });
    const actionCol = cols.find((c) => c.key === "action");
    expect(actionCol?.render).toBeDefined();
    const record = {
      name: "orphan",
      description: "",
      tags: [] as string[],
      isSystem: false,
    } as any;
    const node = actionCol!.render!(undefined as any, record, 0);
    expect(() => render(<>{node}</>)).not.toThrow();
  });
});
