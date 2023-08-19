import { Request, Response } from "express";
import prisma from "../../lib/client";

export class Controller {
  getSkill = async (req: Request, res: Response) => {
    try {
      const skill = await prisma.skill.findFirst({
        where: { ...req.body },
      });
      return res.status(200).json(skill);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Skill not found");
    }
  };

  getSkillById = async (req: Request, res: Response) => {
    try {
      const skill = await prisma.skill.findFirst({
        where: { id: req.params.id },
      });
      return res.status(200).json(skill);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Skill not found");
    }
  };

  getAllSkill = async (req: Request, res: Response) => {
    try {
      const skill = await prisma.skill.findMany({
        where: { ...req.body },
      });
      return res.status(200).json(skill);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Skills not found");
    }
  };

  createSkill = async (req: Request, res: Response) => {
    try {
      const skill = await prisma.skill.create({
        data: { ...req.body },
      });
      return res.status(200).json(skill);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not create skill");
    }
  };

  updateSkill = async (req: Request, res: Response) => {
    try {
      const skill = await prisma.skill.update({
        where: { id: req.params.id },
        data: { ...req.body },
      });
      return res.status(200).json(skill);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not update skill");
    }
  };

  deleteSkill = async (req: Request, res: Response) => {
    try {
      const skill = await prisma.skill.delete({
        where: { id: req.params.id },
      });
      return res.status(200).json(skill);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not delete skill");
    }
  };
}
