import { Controller } from "./main";
import { Router } from "express";

const router = Router();
const controller = new Controller();

router.get("/", controller.getAllSocial);
router.get("/search", controller.getSocial);
router.get("/:id", controller.getSocialById);

router.post("/", controller.createSocial);

router.put("/:id", controller.updateSocial);

router.delete("/:id", controller.deleteSocial);

export { router as SocialRouter };
