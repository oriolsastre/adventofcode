export function dia01(inputArr: string[]): number[] {
  // Formateig compartit
  const resultsMap = new Map<string, number>();
  for (const e of inputArr) {
    const eValue = resultsMap.get(e) || 0;
    resultsMap.set(e, eValue + 1)
  }
  const sortedMap = [...resultsMap].sort((a, b) => a[1] < b[1] ? 1 : -1)

  // Respostes
  // 186276 - 20065374
  const resposta1 = dia0101(sortedMap);
  // 193050 - 226130328
  const resposta2 = dia0102(sortedMap)

  return [resposta1, resposta2];
}

function dia0101(sortedMap: [string, number][]): number {

  const max1 = Number((sortedMap[0] ?? [1, 0])[0]) ?? 1
  const max2 = Number((sortedMap[1] ?? [1, 0])[0]) ?? 1
  const max3 = Number((sortedMap[2] ?? [1, 0])[0]) ?? 1

  return max1 * max2 * max3
}

function dia0102(sortedMap: [string, number][]): number {
  const length = sortedMap.length;

  const min1 = Number((sortedMap[length - 1] ?? [1, 0])[0]) ?? 1
  const min2 = Number((sortedMap[length - 2] ?? [1, 0])[0]) ?? 1
  const min3 = Number((sortedMap[length - 3] ?? [1, 0])[0]) ?? 1

  return min1 * min2 * min3
}