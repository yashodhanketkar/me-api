import { Controller } from "./main";
import { Router } from "express";

const router = Router();
const controller = new Controller();

router.get("/", controller.getAllProject);
router.get("/search", controller.getProject);
router.get("/:id", controller.getProjectById);

router.post("/", controller.createProject);

router.put("/:id", controller.updateProject);

router.delete("/:id", controller.deleteProject);

export { router as ProjectRouter };
