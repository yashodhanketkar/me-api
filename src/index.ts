import express from "express";
import { config } from "dotenv";
import { ExtraRouter, MainRouter } from "./setup";
import { middlewares } from "./setup/middlewares";

// direct configuration
const app = express();
config();

// indirect configuration
const PORT = process.env.PORT;
app.use(middlewares);
app.use("/api", MainRouter);
app.use("/", ExtraRouter);

// start server on predefined port
app.listen(PORT || 5555, () => {
  console.log(`Server is running on http://127.0.0.1:${PORT}`);
});
