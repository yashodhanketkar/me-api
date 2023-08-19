import { Controller } from "./main";
import { Router } from "express";

const router = Router();
const controller = new Controller();

router.get("/", controller.getAllSkill);
router.get("/search", controller.getSkill);
router.get("/:id", controller.getSkillById);

router.post("/", controller.createSkill);

router.put("/:id", controller.updateSkill);

router.delete("/:id", controller.deleteSkill);

export { router as SkillRouter };
