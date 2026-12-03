const colors = { r: 0, o: 1, y: 2, g: 3, b: 4, v: 5 }
type Color = keyof typeof colors
const colorMatrix = ((colors: Record<Color, number>): Record<Color, Record<Color, number>> => {
  const colorMatrix = {
    r: { r: 0, o: 0, y: 0, g: 0, b: 0, v: 0 },
    o: { r: 0, o: 0, y: 0, g: 0, b: 0, v: 0 },
    y: { r: 0, o: 0, y: 0, g: 0, b: 0, v: 0 },
    g: { r: 0, o: 0, y: 0, g: 0, b: 0, v: 0 },
    b: { r: 0, o: 0, y: 0, g: 0, b: 0, v: 0 },
    v: { r: 0, o: 0, y: 0, g: 0, b: 0, v: 0 },
  }
  for (const inici of Object.keys(colors) as Color[]) {
    for (const final of Object.keys(colors) as Color[]) {
      const valorInici = colors[inici]
      let valorFinal = colors[final]
      if (valorFinal <= valorInici) valorFinal += 6
      colorMatrix[inici][final] += valorFinal - valorInici
    }
  }
  return colorMatrix;
})(colors)

export function dia02(input: string): number[] {
  if (process.argv[3] && process.argv[4]) input = process.argv[4]
  // 3564
  const resposta1 = dia0201(input)
  // 5713
  const resposta2 = dia0202(input)
  return [resposta1, resposta2]
}

function dia0201(input: string): number {
  let distancia = 0;
  let prevOrdre = "r" as Color;
  for (let i = 0; i < input.length; i++) {
    const ordre = input[i] as Color;
    distancia += colorMatrix[prevOrdre][ordre]
    prevOrdre = ordre
  }
  return distancia;
}

function dia0202(input: string): number {
  let distancia = 0;
  const sortedMatrix = getSortedMatrix()
  const ordres = recompteOrdres(input as unknown as Color[])
  let ordresN = Object.values(ordres).reduce((acc, curr) => { return acc + curr })
  let currentPos = "r" as Color
  while (ordresN > 0) {
    const newPos = sortedMatrix[currentPos].find(dest => ordres[dest] > 0)
    if (!newPos) break
    distancia += colorMatrix[currentPos][newPos]
    ordres[newPos]--
    currentPos = newPos
    ordresN--
  }

  return distancia;
}

function recompteOrdres(input: Color[]): Record<Color, number> {
  const amounts = { r: 0, o: 0, y: 0, g: 0, b: 0, v: 0 }
  for (const ordre of input) {
    amounts[ordre]++
  }
  return amounts;
}

function getSortedMatrix(): Record<Color, Color[]> {
  const sortedMatrix = {} as Record<Color, any[]>;
  (Object.keys(colors) as Color[]).forEach(color => {
    sortedMatrix[color] = (Object.entries(colorMatrix[color]) as [Color, number][]).sort((a, b) => a[1] < b[1] ? 1 : -1).map(e => e[0])
  })
  return sortedMatrix
}