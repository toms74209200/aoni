"""With --span-report, times each Gherkin step as an OpenTelemetry span and writes the time of each scenario in
Given, When and Then to out/span-timing.txt, slowest first. Under pytest-xdist, each worker hands its times to the
controller, which writes the table."""

from collections import defaultdict
from pathlib import Path

import pytest
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import SimpleSpanProcessor
from opentelemetry.sdk.trace.export.in_memory_span_exporter import InMemorySpanExporter

_SPAN_REPORT_OPTION = "--span-report"

REPORT = Path(__file__).resolve().parents[2] / "out" / "span-timing.txt"

KEYWORDS = ("given", "when", "then")


def pytest_addoption(parser: pytest.Parser) -> None:
    parser.addoption(_SPAN_REPORT_OPTION, action="store_true", help="write the time of each step to " + str(REPORT))


def pytest_configure(config: pytest.Config) -> None:
    if config.getoption(_SPAN_REPORT_OPTION):
        config.pluginmanager.register(SpanTiming(), "span-timing")


class SpanTiming:
    def __init__(self) -> None:
        self.exporter = InMemorySpanExporter()
        provider = TracerProvider()
        provider.add_span_processor(SimpleSpanProcessor(self.exporter))
        self.tracer = provider.get_tracer(__name__)
        self.times = []

    def pytest_bdd_before_step(self, request, step):
        self.step = self.tracer.start_span(
            step.name, attributes={"scenario": request.node.nodeid, "keyword": step.type}
        )

    def pytest_bdd_after_step(self):
        self.step.end()

    def pytest_bdd_step_error(self):
        self.step.end()

    @pytest.hookimpl(optionalhook=True)
    def pytest_testnodedown(self, node):
        self.times.extend(node.workeroutput["span_timing"])

    def pytest_sessionfinish(self, session):
        self.times.extend(
            (span.attributes["scenario"], span.attributes["keyword"], (span.end_time - span.start_time) / 1e6)
            for span in self.exporter.get_finished_spans()
        )
        if hasattr(session.config, "workeroutput"):
            session.config.workeroutput["span_timing"] = self.times
            return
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
