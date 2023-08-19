import { Request, Response } from "express";
import prisma from "../../lib/client";
import { hashPassword, verifyPassword } from "../../auth/passwordhandler";
import { generateToken } from "../../auth/tokenhandler";

export class Controller {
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

  register = async (req: Request, res: Response) => {
    try {
      if (
        await prisma.user.findFirst({
          where: { username: req.body.username },
        })
      )
        return res.status(400).json("User name already exist");

      const user = await prisma.user.create({
        data: {
          ...req.body,
          password: await hashPassword(req.body.password),
        },
      });
      return res.status(201).json(user);
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Registration failed");
    }
  };

  login = async (req: Request, res: Response) => {
    try {
      const user = await prisma.user.findFirst({
        where: { username: req.body.username },
      });
      if (!user) throw new Error("Incorrect credentials");

      const isVerified = await verifyPassword(req.body.password, user.password);
      if (!isVerified) throw new Error("Incorrect credentials");

      const tokens = await generateToken({ user: user.username });

      res.status(200).json({
        message: "User logged in",
        tokens,
      });
    } catch (err) {
      console.log((err as Error).message);
      return res.status(400).json("Login failed");
    }
  };
}
