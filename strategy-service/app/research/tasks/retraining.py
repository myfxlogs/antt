"""Online retraining scheduler — triggers retraining on drift detection."""

import uuid


class RetrainingScheduler:
    """Checks drift metrics and schedules retraining when thresholds are breached."""

    def __init__(self):
        self.scheduled_tasks: list[str] = []

    def check_retraining_needed(
        self,
        drift_metrics: dict,
        threshold: float = 0.1,
    ) -> bool:
        """Determine if retraining is needed based on drift metrics.

        Args:
            drift_metrics: Dict with metric_name -> current_value.
            threshold: Relative change threshold for any single metric.

        Returns:
            True if retraining should be triggered.
        """
        for key, value in drift_metrics.items():
            if isinstance(value, (int, float)) and abs(value) > threshold:
                return True
        return False

    def schedule_retraining(self, ctx: dict) -> str:
        """Schedule a retraining task.

        Args:
            ctx: Dict with keys: model_id, dataset_id, params.

        Returns:
            Task ID string.
        """
        task_id = f"retrain_{uuid.uuid4().hex[:12]}"
        self.scheduled_tasks.append(task_id)
        return task_id
