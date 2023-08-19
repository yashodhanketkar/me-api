import { Request, Response } from "express";
import prisma from "../../lib/client";

export class Controller {
  getProject = async (req: Request, res: Response) => {
    try {
      const project = await prisma.project.findFirst({
        where: { ...req.body },
      });
      return res.status(200).json(project);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Project not found");
    }
  };

  getProjectById = async (req: Request, res: Response) => {
    try {
      const project = await prisma.project.findFirst({
        where: { id: req.params.id },
      });
      return res.status(200).json(project);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Project not found");
    }
  };

  getAllProject = async (req: Request, res: Response) => {
    try {
      const project = await prisma.project.findMany({ where: { ...req.body } });
      return res.status(200).json(project);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Projects not found");
    }
  };

  createProject = async (req: Request, res: Response) => {
    try {
      console.log(req.body);
      const project = await prisma.project.create({ data: { ...req.body } });
      return res.status(200).json(project);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not create project");
    }
  };

  updateProject = async (req: Request, res: Response) => {
    try {
      const project = await prisma.project.update({
        where: { id: req.params.id },
        data: { ...req.body },
      });
      return res.status(200).json(project);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not update project");
    }
  };

  deleteProject = async (req: Request, res: Response) => {
    try {
      const project = await prisma.project.delete({
        where: { id: req.params.id },
      });
      return res.status(200).json(project);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not delete project");
    }
  };
}
