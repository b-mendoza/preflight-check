import { createFileRoute } from "@tanstack/react-router";

const IndexPage = () => (
  <main>
    <h1>Preflight Check</h1>
    <p>The live session view is coming soon.</p>
  </main>
);

export const Route = createFileRoute("/")({ component: IndexPage });
