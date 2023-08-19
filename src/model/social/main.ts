import { Request, Response } from "express";
import prisma from "../../lib/client";

export class Controller {
  getSocial = async (req: Request, res: Response) => {
    try {
      const social = await prisma.social.findFirst({
        where: { ...req.body },
      });
      return res.status(200).json(social);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Social not found");
    }
  };

  getSocialById = async (req: Request, res: Response) => {
    try {
      const social = await prisma.social.findFirst({
        where: { id: req.params.id },
      });
      return res.status(200).json(social);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Social not found");
    }
  };

  getAllSocial = async (req: Request, res: Response) => {
    try {
      const social = await prisma.social.findMany({
        where: { ...req.body },
      });
      return res.status(200).json(social);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Socials not found");
    }
  };

  createSocial = async (req: Request, res: Response) => {
    try {
      const social = await prisma.social.create({
        data: { ...req.body },
      });
      return res.status(200).json(social);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not create social");
    }
  };

  updateSocial = async (req: Request, res: Response) => {
    try {
      const social = await prisma.social.update({
        where: { id: req.params.id },
        data: { ...req.body },
      });
      return res.status(200).json(social);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not update social");
    }
  };

  deleteSocial = async (req: Request, res: Response) => {
    try {
      const social = await prisma.social.delete({
        where: { id: req.params.id },
      });
      return res.status(200).json(social);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not delete social");
    }
  };
}
