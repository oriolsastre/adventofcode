import { exit } from "process";
import { getInput, input2Array } from "./utils.js";
import { dia01 } from "./dies/dia01.js";
import { dia02 } from "./dies/dia02.js";

export async function dia(dia: number): Promise<any[]> {
  const input = await getInput(dia)
  switch (dia) {
    case 1:
      const inputArray = input2Array(input)
      return dia01(inputArray)
    case 2:
      return dia02(input)
    default:
      console.error("No has triat cap dia. npm run start {dia} {true|false}")
      exit(1)
  }
}