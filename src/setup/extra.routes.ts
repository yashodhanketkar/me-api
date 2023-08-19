import { Router, Request, Response } from "express";

const router = Router();

router.get("/", async (req: Request, res: Response) => {
  if (req.method === "GET") {
    return res.json("Server is running");
  } else {
    return res.status(405).json({ error: "405 | Method Not Allowed" });
  }
});

router.get("*", (req: Request, res: Response) => {
  if (req.method === "GET") {
    return res.status(404).json({ error: "404 | Route Not Found" });
  } else {
    return res.status(405).json({ error: "405 | Method Not Allowed" });
  }
});

export { router as ExtraRouter };
