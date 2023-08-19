import express, { json } from "express";
import morgan from "morgan";
import fs from "node:fs";

const app = express();

let logFile = fs.createWriteStream("./server.log", { flags: "a" });

app.use(json());
app.use(morgan("common", { stream: logFile }));

export { app as middlewares };
