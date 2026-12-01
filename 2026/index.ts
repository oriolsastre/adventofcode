import { exit } from "process";
import { dia as resDia } from "./dies.js";

const dia = Number(process.argv[2]);
const exemple = Boolean(process.argv[3]) || false;

if (!dia) {
  console.error("No has triat cap dia. npm run start {dia} {true|false}")
  exit(1)
}

const resposta = await resDia(dia)
console.log(`La resposta de la 1a part del dia ${dia} és: ${resposta[0] || ""}${exemple ? " (Exemple)" : ""}`)
console.log(`La resposta de la 2a part del dia ${dia} és: ${resposta[1] || ""}${exemple ? " (Exemple)" : ""}`)
