import { Controller } from "./main";
import { Router } from "express";

const router = Router();
const controller = new Controller();

router.get("/", controller.getAllResearch);
router.get("/search", controller.getResearch);
router.get("/:id", controller.getResearchById);

router.post("/", controller.createResearch);

router.put("/:id", controller.updateResearch);

router.delete("/:id", controller.deleteResearch);

export { router as ResearchRouter };
