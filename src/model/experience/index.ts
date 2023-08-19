import { Controller } from "./main";
import { Router } from "express";

const router = Router();
const controller = new Controller();

router.get("/", controller.getAllExperience);
router.get("/search", controller.getExperience);
router.get("/:id", controller.getExperienceById);

router.post("/", controller.createExperience);

router.put("/:id", controller.updateExperience);

router.delete("/:id", controller.deleteExperience);

export { router as ExperienceRouter };
