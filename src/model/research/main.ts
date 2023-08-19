import { Request, Response } from "express";
import prisma from "../../lib/client";

export class Controller {
  getResearch = async (req: Request, res: Response) => {
    try {
      const research = await prisma.research.findFirst({
        where: { ...req.body },
      });
      return res.status(200).json(research);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Research not found");
    }
  };

  getResearchById = async (req: Request, res: Response) => {
    try {
      const research = await prisma.research.findFirst({
        where: { id: req.params.id },
      });
      return res.status(200).json(research);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Research not found");
    }
  };

  getAllResearch = async (req: Request, res: Response) => {
    try {
      const research = await prisma.research.findMany({
        where: { ...req.body },
      });
      return res.status(200).json(research);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Researchs not found");
    }
  };

  createResearch = async (req: Request, res: Response) => {
    try {
      const research = await prisma.research.create({ data: { ...req.body } });
      return res.status(200).json(research);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not create research");
    }
  };

  updateResearch = async (req: Request, res: Response) => {
    try {
      const research = await prisma.research.update({
        where: { id: req.params.id },
        data: { ...req.body },
      });
      return res.status(200).json(research);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not update research");
    }
  };

  deleteResearch = async (req: Request, res: Response) => {
    try {
      const research = await prisma.research.delete({
        where: { id: req.params.id },
      });
      return res.status(200).json(research);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not delete research");
    }
  };
}
