import { describe, expect, it } from "vitest";
import { classifySpoilageRisk } from "../app/models";

describe("ColdChain spoilage risk model", () => {
  it("classifies excursion duration into low/medium/high", () => {
    expect(classifySpoilageRisk(0)).toBe("low");
    expect(classifySpoilageRisk(10)).toBe("medium");
    expect(classifySpoilageRisk(25)).toBe("high");
  });
});
