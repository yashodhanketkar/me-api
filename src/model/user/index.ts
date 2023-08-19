import { Controller } from "./main";
import { Router } from "express";

const router = Router();
const controller = new Controller();

router.get("/", controller.getAllUser);
router.get("/search", controller.getUser);
router.get("/:id", controller.getUserById);

router.post("/", controller.createUser);

router.put("/:id", controller.updateUser);

router.delete("/:id", controller.deleteUser);

export { router as UserRouter };
