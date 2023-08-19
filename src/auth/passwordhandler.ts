import { compare, hash } from "bcrypt";

export const hashPassword = async (password: string): Promise<string> => {
  const hashedPasswordString = await hash(password, 10);
  return hashedPasswordString;
};

export const verifyPassword = async (
  providedPassword: string,
  dbPassword: string
): Promise<boolean> => {
  const isVerified = await compare(providedPassword, dbPassword);
  return isVerified;
};
