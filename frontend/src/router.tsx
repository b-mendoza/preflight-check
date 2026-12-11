import { createRouter } from "@tanstack/react-router";

import { routeTree } from "#/routeTree.gen";

const routerOptions = { routeTree };

export const getRouter = () => createRouter(routerOptions);
