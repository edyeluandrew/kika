import { describe, expect, it } from "vitest";
import { apiResponseSchema, healthDataSchema } from "./api";

describe("api response schema", () => {
  it("accepts a valid health envelope", () => {
    const parsed = apiResponseSchema(healthDataSchema).safeParse({
      success: true,
      data: {
        status: "ok",
        service: "kika-api",
        version: "0.1.0",
      },
      error: null,
      requestId: "req_123",
    });

    expect(parsed.success).toBe(true);
  });

  it("rejects envelopes without requestId", () => {
    const parsed = apiResponseSchema(healthDataSchema).safeParse({
      success: true,
      data: { status: "ok", service: "kika-api" },
      error: null,
    });

    expect(parsed.success).toBe(false);
  });
});
