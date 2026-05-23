export const EXPERIMENT_PLAYBOOK_LS = 'anttrader.strategy.experiment.playbook.v1.dismissed';

/** 记录用户是否已首次访问实验详情卡片（job事件流/市场状态/特征向量），首次自动展开，后续默认收拢 */
export const EXPERIMENT_DETAIL_CARDS_VISITED_LS = 'anttrader.strategy.experiment.detailCards.firstVisit.v1';

export const TIMEFRAME_KEYS = ['M1', 'M5', 'M15', 'M30', 'H1', 'H4', 'D1'] as const;

export const maxJobEvents = 20;
