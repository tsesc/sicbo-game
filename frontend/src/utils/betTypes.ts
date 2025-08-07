// Bet Type Definitions and Configurations
export interface BetTypeConfig {
  code: string
  name: string
  category: 'size' | 'parity' | 'sum' | 'single' | 'double' | 'triple' | 'combination'
  odds: number
  description: string
  position: {
    row: number
    col: number
    width?: number
    height?: number
  }
}

// All available bet types with their configurations
export const BET_TYPES: BetTypeConfig[] = [
  // Size Bets (大小)
  {
    code: 'BIG',
    name: '大',
    category: 'size',
    odds: 1.0,
    description: '總點數11-17 (不包括圍骰)',
    position: { row: 0, col: 0, width: 2 }
  },
  {
    code: 'SMALL',
    name: '小',
    category: 'size',
    odds: 1.0,
    description: '總點數4-10 (不包括圍骰)',
    position: { row: 0, col: 2, width: 2 }
  },

  // Parity Bets (單雙)
  {
    code: 'ODD',
    name: '單',
    category: 'parity',
    odds: 1.0,
    description: '總點數為單數',
    position: { row: 1, col: 0, width: 2 }
  },
  {
    code: 'EVEN',
    name: '雙',
    category: 'parity',
    odds: 1.0,
    description: '總點數為雙數',
    position: { row: 1, col: 2, width: 2 }
  },

  // Sum Bets (點數總和)
  {
    code: 'SUM_4',
    name: '4',
    category: 'sum',
    odds: 60.0,
    description: '總和為4',
    position: { row: 2, col: 0 }
  },
  {
    code: 'SUM_5',
    name: '5',
    category: 'sum',
    odds: 30.0,
    description: '總和為5',
    position: { row: 2, col: 1 }
  },
  {
    code: 'SUM_6',
    name: '6',
    category: 'sum',
    odds: 17.0,
    description: '總和為6',
    position: { row: 2, col: 2 }
  },
  {
    code: 'SUM_7',
    name: '7',
    category: 'sum',
    odds: 12.0,
    description: '總和為7',
    position: { row: 2, col: 3 }
  },
  {
    code: 'SUM_8',
    name: '8',
    category: 'sum',
    odds: 8.0,
    description: '總和為8',
    position: { row: 3, col: 0 }
  },
  {
    code: 'SUM_9',
    name: '9',
    category: 'sum',
    odds: 6.0,
    description: '總和為9',
    position: { row: 3, col: 1 }
  },
  {
    code: 'SUM_10',
    name: '10',
    category: 'sum',
    odds: 6.0,
    description: '總和為10',
    position: { row: 3, col: 2 }
  },
  {
    code: 'SUM_11',
    name: '11',
    category: 'sum',
    odds: 6.0,
    description: '總和為11',
    position: { row: 3, col: 3 }
  },
  {
    code: 'SUM_12',
    name: '12',
    category: 'sum',
    odds: 6.0,
    description: '總和為12',
    position: { row: 4, col: 0 }
  },
  {
    code: 'SUM_13',
    name: '13',
    category: 'sum',
    odds: 8.0,
    description: '總和為13',
    position: { row: 4, col: 1 }
  },
  {
    code: 'SUM_14',
    name: '14',
    category: 'sum',
    odds: 12.0,
    description: '總和為14',
    position: { row: 4, col: 2 }
  },
  {
    code: 'SUM_15',
    name: '15',
    category: 'sum',
    odds: 17.0,
    description: '總和為15',
    position: { row: 4, col: 3 }
  },
  {
    code: 'SUM_16',
    name: '16',
    category: 'sum',
    odds: 30.0,
    description: '總和為16',
    position: { row: 5, col: 0 }
  },
  {
    code: 'SUM_17',
    name: '17',
    category: 'sum',
    odds: 60.0,
    description: '總和為17',
    position: { row: 5, col: 1 }
  },

  // Single Dice (單骰)
  {
    code: 'SINGLE_1',
    name: '單1',
    category: 'single',
    odds: 1.0,
    description: '至少一骰為1',
    position: { row: 6, col: 0 }
  },
  {
    code: 'SINGLE_2',
    name: '單2',
    category: 'single',
    odds: 1.0,
    description: '至少一骰為2',
    position: { row: 6, col: 1 }
  },
  {
    code: 'SINGLE_3',
    name: '單3',
    category: 'single',
    odds: 1.0,
    description: '至少一骰為3',
    position: { row: 6, col: 2 }
  },
  {
    code: 'SINGLE_4',
    name: '單4',
    category: 'single',
    odds: 1.0,
    description: '至少一骰為4',
    position: { row: 6, col: 3 }
  },
  {
    code: 'SINGLE_5',
    name: '單5',
    category: 'single',
    odds: 1.0,
    description: '至少一骰為5',
    position: { row: 6, col: 4 }
  },
  {
    code: 'SINGLE_6',
    name: '單6',
    category: 'single',
    odds: 1.0,
    description: '至少一骰為6',
    position: { row: 6, col: 5 }
  },

  // Double Dice (雙骰)
  {
    code: 'DOUBLE_1',
    name: '雙1',
    category: 'double',
    odds: 10.0,
    description: '至少兩骰為1',
    position: { row: 7, col: 0 }
  },
  {
    code: 'DOUBLE_2',
    name: '雙2',
    category: 'double',
    odds: 10.0,
    description: '至少兩骰為2',
    position: { row: 7, col: 1 }
  },
  {
    code: 'DOUBLE_3',
    name: '雙3',
    category: 'double',
    odds: 10.0,
    description: '至少兩骰為3',
    position: { row: 7, col: 2 }
  },
  {
    code: 'DOUBLE_4',
    name: '雙4',
    category: 'double',
    odds: 10.0,
    description: '至少兩骰為4',
    position: { row: 7, col: 3 }
  },
  {
    code: 'DOUBLE_5',
    name: '雙5',
    category: 'double',
    odds: 10.0,
    description: '至少兩骰為5',
    position: { row: 7, col: 4 }
  },
  {
    code: 'DOUBLE_6',
    name: '雙6',
    category: 'double',
    odds: 10.0,
    description: '至少兩骰為6',
    position: { row: 7, col: 5 }
  },

  // Triple Dice (圍骰)
  {
    code: 'TRIPLE_1',
    name: '圍1',
    category: 'triple',
    odds: 180.0,
    description: '三骰皆為1',
    position: { row: 8, col: 0 }
  },
  {
    code: 'TRIPLE_2',
    name: '圍2',
    category: 'triple',
    odds: 180.0,
    description: '三骰皆為2',
    position: { row: 8, col: 1 }
  },
  {
    code: 'TRIPLE_3',
    name: '圍3',
    category: 'triple',
    odds: 180.0,
    description: '三骰皆為3',
    position: { row: 8, col: 2 }
  },
  {
    code: 'TRIPLE_4',
    name: '圍4',
    category: 'triple',
    odds: 180.0,
    description: '三骰皆為4',
    position: { row: 8, col: 3 }
  },
  {
    code: 'TRIPLE_5',
    name: '圍5',
    category: 'triple',
    odds: 180.0,
    description: '三骰皆為5',
    position: { row: 8, col: 4 }
  },
  {
    code: 'TRIPLE_6',
    name: '圍6',
    category: 'triple',
    odds: 180.0,
    description: '三骰皆為6',
    position: { row: 8, col: 5 }
  },

  // Any Triple (任意圍骰)
  {
    code: 'ANY_TRIPLE',
    name: '全圍',
    category: 'triple',
    odds: 30.0,
    description: '任意圍骰',
    position: { row: 9, col: 0, width: 6 }
  },

  // Combination Bets (組合投注)
  {
    code: 'COMB_1_2',
    name: '1-2',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現1和2',
    position: { row: 10, col: 0 }
  },
  {
    code: 'COMB_1_3',
    name: '1-3',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現1和3',
    position: { row: 10, col: 1 }
  },
  {
    code: 'COMB_1_4',
    name: '1-4',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現1和4',
    position: { row: 10, col: 2 }
  },
  {
    code: 'COMB_1_5',
    name: '1-5',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現1和5',
    position: { row: 10, col: 3 }
  },
  {
    code: 'COMB_1_6',
    name: '1-6',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現1和6',
    position: { row: 10, col: 4 }
  },
  {
    code: 'COMB_2_3',
    name: '2-3',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現2和3',
    position: { row: 11, col: 0 }
  },
  {
    code: 'COMB_2_4',
    name: '2-4',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現2和4',
    position: { row: 11, col: 1 }
  },
  {
    code: 'COMB_2_5',
    name: '2-5',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現2和5',
    position: { row: 11, col: 2 }
  },
  {
    code: 'COMB_2_6',
    name: '2-6',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現2和6',
    position: { row: 11, col: 3 }
  },
  {
    code: 'COMB_3_4',
    name: '3-4',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現3和4',
    position: { row: 11, col: 4 }
  },
  {
    code: 'COMB_3_5',
    name: '3-5',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現3和5',
    position: { row: 12, col: 0 }
  },
  {
    code: 'COMB_3_6',
    name: '3-6',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現3和6',
    position: { row: 12, col: 1 }
  },
  {
    code: 'COMB_4_5',
    name: '4-5',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現4和5',
    position: { row: 12, col: 2 }
  },
  {
    code: 'COMB_4_6',
    name: '4-6',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現4和6',
    position: { row: 12, col: 3 }
  },
  {
    code: 'COMB_5_6',
    name: '5-6',
    category: 'combination',
    odds: 6.0,
    description: '兩粒骰子分別出現5和6',
    position: { row: 12, col: 4 }
  },
]

// Helper functions
export const getBetTypeByCode = (code: string): BetTypeConfig | undefined => {
  return BET_TYPES.find(bet => bet.code === code)
}

export const getBetTypesByCategory = (category: string): BetTypeConfig[] => {
  return BET_TYPES.filter(bet => bet.category === category)
}

export const formatOdds = (odds: number): string => {
  if (odds === 1.0) return '1:1'
  return `${odds}:1`
}

export const calculatePayout = (amount: number, odds: number): number => {
  return amount * odds
}