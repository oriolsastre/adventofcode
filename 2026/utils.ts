import "dotenv/config"
import * as https from "https"
import * as fs from "fs"

const session = process.env.AOC_SESSION || "" as string;
const email = process.env.EMAIL || "" as string;

const dataPath = "./data"
const exemplesPath = `${dataPath}/exemples`
const webPath = `${dataPath}/web`

async function getInput(dia: number): Promise<string> {
  if (!dia) throw new Error("No has triat cap dia");

  const exemple = Boolean(process.argv[3]) || false;
  if (exemple) {
    // Llegir exemple descarregat
    return new Promise((resolve, reject) => {
      fs.readFile(`${exemplesPath}/${dia}.txt`, (err, data) => {
        if (err) reject(err)
        console.info("Input llegit de l'exemple");
        resolve(data.toString().trim())
      })
    })
  } else {
    // Mirar si ja he cridata algun cop les dades
    // Si no, cridar-les i guardar-les
    return new Promise((resolve, reject) => {
      fs.readFile(`${webPath}/${dia}.txt`, { flag: 'r' }, (err, data) => {
        if (err) {
          console.info("Input cachejat no trobat")
          const inputWeb = inputFromWeb(dia);
          inputWeb.then(data => {
            fs.writeFile(`${webPath}/${dia}.txt`, data, () => {
              console.info("Input guardat a cache")
            });
          })
          resolve(inputWeb)
        } else {
          console.info("Input llegit de cache")
          resolve(data.toString().trim())
        }
      })
    })
  }
}

async function inputFromWeb(dia: number): Promise<string> {
  const url = new URL(`http://adventofcode.com/2026/day/${dia}/input`);
  const reqOptions = {
    method: "GET",
    hostname: url.hostname,
    path: url.pathname,
    headers: {
      "Cookie": `session=${session}`,
      "user-agent": `https://github.com/oriolsastre/adventofcode (${email})`
    }
  } as https.RequestOptions
  return new Promise((resolve, reject) => {
    const req = https.request(reqOptions, res => {
      console.info("Input llegit del web");
      // if (res.statusCode !== 200) {
      //   res.resume(); // descarta el body
      //   return reject(new Error(`HTTP ${res.statusCode}`));
      // }
      res.setEncoding("utf8");
      let body = "";
      res.on("data", (chunk: string) => (body += chunk));
      res.on("end", () => resolve(body.trim()));
    });
    req.on("error", reject);
    req.end();
  })
}

function input2Array(input: string): string[] {
  const array = [] as string[];
  const rawArray = input.split("\n");
  for (let element of rawArray) {
    element = element.trim();
    if (element.length) array.push(element);
  }
  return array
}

export { getInput, input2Array }