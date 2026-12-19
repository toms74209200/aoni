"""With --span-report, times each Gherkin step as an OpenTelemetry span and writes the time of each scenario in
Given, When and Then to out/span-timing.txt, slowest first. Under pytest-xdist, each worker hands its times to the
controller, which writes the table."""

from collections import defaultdict
from pathlib import Path

import pytest
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import SimpleSpanProcessor
from opentelemetry.sdk.trace.export.in_memory_span_exporter import InMemorySpanExporter
from opentelemetry.trace import Span
from pytest_bdd.parser import Step
from xdist.workermanage import WorkerController

_SPAN_REPORT_OPTION = "--span-report"

REPORT = Path(__file__).resolve().parents[2] / "out" / "span-timing.txt"

KEYWORDS = ("given", "when", "then")


def pytest_addoption(parser: pytest.Parser) -> None:
    parser.addoption(_SPAN_REPORT_OPTION, action="store_true", help="write the time of each step to " + str(REPORT))


def pytest_configure(config: pytest.Config) -> None:
    if not config.getoption(_SPAN_REPORT_OPTION):
        return
    if hasattr(config, "workerinput"):
        config.pluginmanager.register(WorkerTiming(), "span-timing")
    else:
        config.pluginmanager.register(ReportTiming(), "span-timing")


class StepTiming:
    """Times each step of the scenarios run in this process as a span."""

    def __init__(self) -> None:
        self.exporter = InMemorySpanExporter()
        provider = TracerProvider()
        provider.add_span_processor(SimpleSpanProcessor(self.exporter))
        self.tracer = provider.get_tracer(__name__)
        self.step: Span | None = None

    def pytest_bdd_before_step(self, request: pytest.FixtureRequest, step: Step) -> None:
        self.step = self.tracer.start_span(step.name, attributes={"scenario": request.node.nodeid, "keyword": step.type})

    def pytest_bdd_after_step(self) -> None:
        self.step.end()

    def pytest_bdd_step_error(self) -> None:
        self.step.end()

    def finished(self) -> list[tuple[str, str, float]]:
        """Gives the scenario, the keyword and the milliseconds of each step that ended."""
        return [
            (span.attributes["scenario"], span.attributes["keyword"], (span.end_time - span.start_time) / 1e6)
            for span in self.exporter.get_finished_spans()
        ]


class WorkerTiming(StepTiming):
    """Hands the times of a pytest-xdist worker to the controller."""

    def pytest_sessionfinish(self, session: pytest.Session) -> None:
        session.config.workeroutput["span_timing"] = self.finished()


class ReportTiming(StepTiming):
    """Gathers the times of this process and of any worker, and writes the table."""

    def __init__(self) -> None:
        super().__init__()
        self.times: list[tuple[str, str, float]] = []

    @pytest.hookimpl(optionalhook=True)
    def pytest_testnodedown(self, node: WorkerController) -> None:
        self.times.extend(getattr(node, "workeroutput", {}).get("span_timing", []))

    def pytest_sessionfinish(self, session: pytest.Session) -> None:
        self.times.extend(self.finished())
        scenarios = defaultdict(lambda: dict.fromkeys(KEYWORDS, 0.0))
        for scenario, keyword, milliseconds in self.times:
            scenarios[scenario][keyword] += milliseconds
        rows = sorted(
            ([scenario, *times.values(), sum(times.values())] for scenario, times in scenarios.items()),
            key=lambda row: row[-1],
            reverse=True,
        )
        width = max([len("Scenario"), *(len(row[0]) for row in rows)])
        lines = [f"{'Scenario':<{width}} | Given (ms) | When (ms) | Then (ms) | Total (ms)"]
        lines += [
            f"{scenario:<{width}} | {given:>10.2f} | {when:>9.2f} | {then:>9.2f} | {total:>10.2f}"
            for scenario, given, when, then, total in rows
        ]
        REPORT.parent.mkdir(parents=True, exist_ok=True)
        REPORT.write_text("\n".join(lines) + "\n")
