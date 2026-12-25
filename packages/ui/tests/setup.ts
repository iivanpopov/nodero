import { afterEach } from "vite-plus/test"

import { cleanup } from "./render"

import "../src/styles/index.css"

afterEach(cleanup)
