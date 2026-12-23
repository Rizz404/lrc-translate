import type { Line } from "../api/types";

/** Whether the AI reviewer doubts the text the line has now. */
export const isDoubtful = (line: Line) => line.needs_review && line.review?.translation === line.translation;
