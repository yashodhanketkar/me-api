import { Request, Response } from "express";
import prisma from "../../lib/client";

export class Controller {
  getExperience = async (req: Request, res: Response) => {
    try {
      const experience = await prisma.experience.findFirst({
        where: { ...req.body },
      });
      return res.status(200).json(experience);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Experience not found");
    }
  };

  getExperienceById = async (req: Request, res: Response) => {
    try {
      const experience = await prisma.experience.findFirst({
        where: { id: req.params.id },
      });
      return res.status(200).json(experience);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Experience not found");
    }
  };

  getAllExperience = async (req: Request, res: Response) => {
    try {
      const experience = await prisma.experience.findMany({
        where: { ...req.body },
      });
      return res.status(200).json(experience);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Experiences not found");
    }
  };

  createExperience = async (req: Request, res: Response) => {
    try {
      const experience = await prisma.experience.create({
        data: { ...req.body },
      });
      return res.status(200).json(experience);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not create experience");
    }
  };

  updateExperience = async (req: Request, res: Response) => {
    try {
      const experience = await prisma.experience.update({
        where: { id: req.params.id },
        data: { ...req.body },
      });
      return res.status(200).json(experience);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not update experience");
    }
  };

  deleteExperience = async (req: Request, res: Response) => {
    try {
      const experience = await prisma.experience.delete({
        where: { id: req.params.id },
      });
      return res.status(200).json(experience);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not delete experience");
    }
  };
}
