import { render, screen } from "@testing-library/react";
import { LoadingScreen } from "../LoadingScreen";

describe("LoadingScreen", () => {
  it("announces loading without pretending to show determinate progress", () => {
    render(<LoadingScreen />);
    expect(screen.getByRole("main")).toHaveAttribute("aria-busy", "true");
    expect(
      screen.getByRole("heading", { name: "FlowLens" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent(
      "正在加载流量观测界面…",
    );
    expect(screen.queryByRole("progressbar")).not.toBeInTheDocument();
    expect(document.querySelector(".loading-brand")).toHaveAttribute(
      "src",
      `${import.meta.env.BASE_URL}favicon.svg`,
    );
  });
});
