The rest of the chapters will be added as I progress further through this book, I started reading this book on and off from February 2026.

## Chapter 31. Monitoring.
Monitoring is the act of observing a system to check its health, status, or behaviour.

### Chapter 31.4. Alerts.
- an alert has to be actionable and tied to something with real system impact (SLO in the book's example)
- Recall is the percentage of significant events that triggered an alert (E_a/E)
- Precision is the ratio of significant events over all alerts (E_s/A)
- Burn rate is defined as the percentage of the error budget consumed over the percentage of the SLO time window that has elapsed (Err_b/T_slo)
  - this is the rate of exhaustion of the error budget. It can be used for alerting somebody on call if it is draining at too high of a rate.
- When an alert triggers, it should link to a runbook and a list of actions that the engineer should take (if possible).

### Chapter 31.5. Dashboards.
> Good dashboards don't happen by coincidence.

- Every dashboard should be made with the user in mind, based on what they want to see and at which level of detail.
- Dashboards can be used to quantify the impact of incidents on users by checking how much of the SLO error rate it burned. (SLO dashboard)

![Diagram showing Public API, SLO, and Service C dashboards around an API gateway and three services](/static/img/uds-dashboard-types.png)

*Figure 31.3: Types of dashboards.*

- A Public API dashboard shows statistics of the public API of a service / system. This includes:
  - Request count, request size, response type and response size.
  - **(Request statistics)** How much time certain requests took, requests that might've failed, health of the external dependencies.
  - Counts per response type (**# of GET, POST, PUT etc.**)
- Service dashboard is the metrics for all of the downstream and upstream dependencies of a service.
- **Best practices:**
  - Use a universal timestamp (UTC)
  - Keep the most important metrics at the top
  - Configure dashboards via git
  - Keep one chart to having metrics of similar ranges (min and max of each line is similar)
  - Keep horizontal lines for alert thresholds.
  - Add runbooks, a description, related dashboards, and escalation contacts to each chart.
  - Keep vertical lines for each relevant deployment (let's say you committed a new "performance boost", the vertical line shows if that performance boost is actually valid.)

![Time-series chart of server requests with a vertical dashed annotation marking an event](/static/img/uds-dashboard-deployment-marker.png)

*Grafana vertical annotation marker. Source: Grafana Labs / [Annotate visualizations | Grafana Cloud documentation](https://grafana.com/docs/grafana-cloud/learn-and-build/visualizations/dashboards/build-dashboards/annotate-visualizations/).*

### Chapter 31.6. On call.
- Make the developers be responsible for the resiliency and operability of a system. It is better for the developer himself to be on call as they know the intricacies of the system.
- All communication regarding the steps taken to resolve an incident should be done in an org wide chat which can be seen by other engineers.
- The first step is always mitigation. Only after that do you resolve the root cause.
- If an incident eats up too much of the SLO budget, a postmortem should be written. A postmortem outlines the root cause, is blameless, and explains how to prevent it in the future.
