import { Controller } from "./main";
import { Router } from "express";

const router = Router();
const controller = new Controller();

router.get("/", controller.getAllUser);
router.get("/:id", controller.getUserById);

router.post("/", controller.createUser);
router.post("/login", controller.login);
router.post("/register", controller.register);

router.put("/:id", controller.updateUser);

router.delete("/:id", controller.deleteUser);

export { router as UserRouter };
