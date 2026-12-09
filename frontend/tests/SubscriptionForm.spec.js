import { describe, it, expect, vi } from "vitest";
import { mount } from "@vue/test-utils";
import SubscriptionForm from "../src/components/SubscriptionForm.vue";

describe("SubscriptionForm Component", () => {
  it("should emit submit event when form is submitted with valid URL", async () => {
    const wrapper = mount(SubscriptionForm);

    const input = wrapper.find("input");
    await input.setValue("https://example.com/feed");

    const form = wrapper.find("form");
    await form.trigger("submit");

    expect(wrapper.emitted("submit")).toBeTruthy();
    expect(wrapper.emitted("submit")[0]).toEqual(["https://example.com/feed"]);
  });

  it("should not emit submit event when URL is empty", async () => {
    const wrapper = mount(SubscriptionForm);

    const input = wrapper.find("input");
    await input.setValue("");

    const form = wrapper.find("form");
    await form.trigger("submit");

    expect(wrapper.emitted("submit")).toBeFalsy();
  });

  it("should clear input after successful submission", async () => {
    const wrapper = mount(SubscriptionForm);

    const input = wrapper.find("input");
    await input.setValue("https://example.com/feed");

    const form = wrapper.find("form");
    await form.trigger("submit");

    expect(input.element.value).toBe("");
  });
});
