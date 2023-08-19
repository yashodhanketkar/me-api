import { Controller } from "./main";
import { Router } from "express";

const router = Router();
const controller = new Controller();

router.get("/", controller.getAllEducation);
router.get("/search", controller.getEducation);
router.get("/:id", controller.getEducationById);

router.post("/", controller.createEducation);

router.put("/:id", controller.updateEducation);

router.delete("/:id", controller.deleteEducation);

export { router as EducationRouter };
