import { Router } from "express";
import {
  EducationRouter,
  ExperienceRouter,
  ProjectRouter,
  ResearchRouter,
  SkillRouter,
  SocialRouter,
  UserRouter,
} from "../model";

const router = Router();

router.use("/education", EducationRouter);
router.use("/expereince", ExperienceRouter);
router.use("/project", ProjectRouter);
router.use("/research", ResearchRouter);
router.use("/skill", SkillRouter);
router.use("/social", SocialRouter);
router.use("/user", UserRouter);

export { router as MainRouter };
