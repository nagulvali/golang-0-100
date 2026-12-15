import type {PluginOptions} from '@docusaurus/plugin-content-docs';

type SidebarItemsGenerator = PluginOptions['sidebarItemsGenerator'];
type SidebarItem = Awaited<ReturnType<SidebarItemsGenerator>>[number];

/**
 * Labels every sidebar entry with its folder number and its README heading,
 * so `01.basics/06.control-flow/01.if-else` reads "1. if and else".
 */
const sidebarItemsGenerator: SidebarItemsGenerator = async ({
  defaultSidebarItemsGenerator,
  ...args
}) => {
  const docsById = new Map(args.docs.map((doc) => [doc.id, doc]));

  function labelFor(id: string): string | undefined {
    const doc = docsById.get(id);
    if (!doc) return undefined;
    if (doc.sourceDirName === '.') return 'Course overview';
    const segments = doc.sourceDirName.split('/');
    const number = /^(\d+)\./.exec(segments[segments.length - 1])?.[1];
    // Part headings look like "01.basics: Basics"; keep only the name.
    const title = doc.title.replace(/^\d+\.[\w-]+:\s*/, '').replace(/`/g, '');
    if (number === undefined) return title;
    // Parts keep the two digits of their folder; topics and lessons use 1, 2, 3.
    return segments.length === 1
      ? `${number} · ${title}`
      : `${Number(number)}. ${title}`;
  }

  function relabel(item: SidebarItem): SidebarItem {
    if (item.type === 'category') {
      const label =
        item.link?.type === 'doc' ? labelFor(item.link.id) : undefined;
      return {
        ...item,
        label: label ?? item.label,
        items: item.items.map(relabel),
      };
    }
    if (item.type === 'doc') {
      return {...item, label: labelFor(item.id) ?? item.label};
    }
    return item;
  }

  const items = (await defaultSidebarItemsGenerator(args)).map(relabel);
  const isOverview = (item: SidebarItem) =>
    item.type === 'doc' && docsById.get(item.id)?.sourceDirName === '.';
  return [
    ...items.filter(isOverview),
    ...items.filter((item) => !isOverview(item)),
  ];
};

export default sidebarItemsGenerator;
