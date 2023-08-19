import { Request, Response } from "express";
import prisma from "../../lib/client";

export class Controller {
  getEducation = async (req: Request, res: Response) => {
    try {
      const education = await prisma.education.findFirst({
        where: { ...req.body },
      });
      return res.status(200).json(education);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Education not found");
    }
  };

  getEducationById = async (req: Request, res: Response) => {
    try {
      const education = await prisma.education.findFirst({
        where: { id: req.params.id },
      });
      return res.status(200).json(education);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Education not found");
    }
  };

  getAllEducation = async (req: Request, res: Response) => {
    try {
      const education = await prisma.education.findMany({
        where: { ...req.body },
      });
      return res.status(200).json(education);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Educations not found");
    }
  };

  createEducation = async (req: Request, res: Response) => {
    try {
      const education = await prisma.education.create({
        data: { ...req.body },
      });
      return res.status(200).json(education);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not create education");
    }
  };

  updateEducation = async (req: Request, res: Response) => {
    try {
      const education = await prisma.education.update({
        where: { id: req.params.id },
        data: { ...req.body },
      });
      return res.status(200).json(education);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not update education");
    }
  };

  deleteEducation = async (req: Request, res: Response) => {
    try {
      const education = await prisma.education.delete({
        where: { id: req.params.id },
      });
      return res.status(200).json(education);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not delete education");
    }
  };
}
