import { Request, Response } from "express";
import prisma from "../../lib/client";

export class Controller {
  getUser = async (req: Request, res: Response) => {
    try {
      const user = await prisma.user.findFirst({
        where: { ...req.body },
      });
      return res.status(200).json(user);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("User not found");
    }
  };

  getUserById = async (req: Request, res: Response) => {
    try {
      const user = await prisma.user.findFirst({
        where: { id: req.params.id },
      });
      return res.status(200).json(user);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("User not found");
    }
  };

  getAllUser = async (req: Request, res: Response) => {
    try {
      const user = await prisma.user.findMany({
        where: { ...req.body },
      });
      return res.status(200).json(user);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(404).json("Users not found");
    }
  };

  createUser = async (req: Request, res: Response) => {
    try {
      const user = await prisma.user.create({
        data: { ...req.body },
      });
      return res.status(200).json(user);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not create user");
    }
  };

  updateUser = async (req: Request, res: Response) => {
    try {
      const user = await prisma.user.update({
        where: { id: req.params.id },
        data: { ...req.body },
      });
      return res.status(200).json(user);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not update user");
    }
  };

  deleteUser = async (req: Request, res: Response) => {
    try {
      const user = await prisma.user.delete({
        where: { id: req.params.id },
      });
      return res.status(200).json(user);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Could not delete user");
    }
  };
}
