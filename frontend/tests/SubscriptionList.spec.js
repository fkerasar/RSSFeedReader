import { describe, it, expect } from "vitest";
import { mount } from "@vue/test-utils";
import SubscriptionList from "../src/components/SubscriptionList.vue";

describe("SubscriptionList Component", () => {
  it("should render empty list initially", () => {
    const wrapper = mount(SubscriptionList, {
      props: {
        subscriptions: [],
      },
    });

    const items = wrapper.findAll("li");
    expect(items.length).toBe(0);
  });

  it("should display subscription URLs from props", () => {
    const subscriptions = [
      {
        id: "1",
        url: "https://example1.com/feed",
        added_at: "2026-12-09T20:00:00Z",
      },
      {
        id: "2",
        url: "https://example2.com/feed",
        added_at: "2026-12-09T20:01:00Z",
      },
    ];

    const wrapper = mount(SubscriptionList, {
      props: {
        subscriptions,
      },
    });

    const text = wrapper.text();
    expect(text).toContain("https://example1.com/feed");
    expect(text).toContain("https://example2.com/feed");
  });

  it("should render URLs as text, not HTML", () => {
    const subscriptions = [
      {
        id: "1",
        url: '<script>alert("XSS")</script>',
        added_at: "2026-12-09T20:00:00Z",
      },
    ];

    const wrapper = mount(SubscriptionList, {
      props: {
        subscriptions,
      },
    });

    const html = wrapper.html();
    expect(html).not.toContain("<script>");
    expect(html).toContain("&lt;script&gt;");
  });
});
