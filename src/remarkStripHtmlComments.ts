type Node = {type: string; value?: string; children?: Node[]};

/**
 * Drops HTML comments from the rendered pages. Docusaurus turns them into JS
 * comments, and a lesson note containing a shell pattern that ends in "*" + "/"
 * would close that comment early and break the build.
 *
 * Comments starting with "#" are kept: `## Title <!-- #custom-id -->` sets a
 * heading's anchor.
 */
export default function remarkStripHtmlComments() {
  return function transform(node: Node): void {
    if (node.type === 'html' && node.value) {
      node.value = node.value.replace(/<!--(?!\s*#)[\s\S]*?-->/g, '');
    }
    node.children?.forEach(transform);
  };
}
