import { describe, expect, it } from "vitest";
import { loginFormSchema, registerFormSchema } from "./auth";

describe("auth form schemas", () => {
  it("accepts a valid registration payload", () => {
    const parsed = registerFormSchema.safeParse({
      email: "friend@kika.app",
      password: "ValidPass1",
      displayName: "Amina",
      countryCode: "ug",
    });

    expect(parsed.success).toBe(true);
    if (parsed.success) {
      expect(parsed.data.countryCode).toBe("UG");
    }
  });

  it("rejects weak passwords", () => {
    const parsed = registerFormSchema.safeParse({
      email: "friend@kika.app",
      password: "password",
      displayName: "Amina",
    });

    expect(parsed.success).toBe(false);
  });

  it("requires login fields", () => {
    const parsed = loginFormSchema.safeParse({
      email: "not-an-email",
      password: "",
    });

    expect(parsed.success).toBe(false);
  });
});
